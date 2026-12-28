package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/CaioSilveira63/persona/internal/server"
)

var client = &http.Client{
	Timeout:       30 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

const maxResponse = 64 << 20

// call sends a request and returns the raw response.
func (c config) call(method, path string, body []byte) (int, []byte, error) {
	req, err := http.NewRequest(method, strings.TrimRight(c.URL, "/")+path, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("User-Agent", "persona-cli/"+server.Version)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	res, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, maxResponse))
	return res.StatusCode, data, err
}

// request sends JSON and decodes a successful reply into out.
func (c config) request(method, path string, in, out any) error {
	var body []byte
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return err
		}
	}
	status, data, err := c.call(method, path, body)
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		return failure(status, data)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(data, out)
}

func failure(status int, data []byte) error {
	var r server.Reply
	if json.Unmarshal(data, &r) == nil && r.Error != "" {
		return errors.New(r.Error)
	}
	if status == http.StatusUnauthorized {
		return errors.New("unauthorized: the login is missing, expired or revoked (persona login <url>)")
	}
	return fmt.Errorf("server answered %d %s", status, http.StatusText(status))
}

// command posts a call whose reply carries output, notes and an error.
func (c config) command(path string, in any, stdout, stderr io.Writer) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	status, data, err := c.call(http.MethodPost, path, body)
	if err != nil {
		return err
	}
	var r server.Reply
	if (status != http.StatusOK && status != http.StatusUnprocessableEntity) || json.Unmarshal(data, &r) != nil {
		return failure(status, data)
	}
	if r.Output != "" {
		fmt.Fprintln(stdout, strings.TrimSuffix(r.Output, "\n"))
	}
	if r.Notes != "" {
		fmt.Fprintln(stderr, r.Notes)
	}
	if r.Error != "" {
		return errors.New(r.Error)
	}
	return nil
}
