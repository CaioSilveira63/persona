package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/CaioSilveira63/persona/internal/server"
)

// transfers have no overall limit: a large file takes as long as it takes.
var transfers = &http.Client{
	Transport:     &http.Transport{Proxy: http.ProxyFromEnvironment, ResponseHeaderTimeout: 5 * time.Minute},
	CheckRedirect: client.CheckRedirect,
}

func (c config) transfer(method, route string, body io.Reader, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequest(method, strings.TrimRight(c.URL, "/")+route, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "persona-cli/"+server.Version)
	req.Header.Set("Authorization", "Bearer "+c.Token)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := transfers.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		defer res.Body.Close()
		data, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
		return nil, failure(res.StatusCode, data)
	}
	return res, nil
}

// upload sends a file in pieces and returns its id.
func (c config) upload(f *os.File) (string, error) {
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("not a regular file")
	}
	var started struct {
		ID    string `json:"id"`
		Piece int64  `json:"piece"`
	}
	if err := c.request(http.MethodPost, "/api/upload", map[string]int64{"size": info.Size()}, &started); err != nil {
		return "", err
	}
	if started.Piece <= 0 {
		return "", errors.New("the server gave a bad answer")
	}
	piece := make([]byte, started.Piece)
	for at := int64(0); at < info.Size(); at += started.Piece {
		n, err := f.ReadAt(piece, at)
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		res, err := c.transfer(http.MethodPut, fmt.Sprintf("/api/upload?at=%d", at), bytes.NewReader(piece[:n]),
			map[string]string{"X-Persona-Upload": started.ID, "Content-Type": "application/octet-stream"})
		if err != nil {
			return "", err
		}
		res.Body.Close()
	}
	return started.ID, nil
}

func put(c config, args []string) error {
	rest, version, _, err := takeOptions(args)
	if err != nil {
		return err
	}
	if len(rest) != 2 {
		return errors.New("usage: persona put <local file> <path> [--version N]  (a path ending in / keeps the name)")
	}
	to := rest[1]
	if strings.HasSuffix(to, "/") {
		to += filepath.Base(rest[0])
	}
	f, err := os.Open(rest[0])
	if err != nil {
		return err
	}
	defer f.Close()
	id, err := c.upload(f)
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{"path": to, "upload": id, "version": version})
	if err != nil {
		return err
	}
	res, err := c.transfer(http.MethodPut, "/api/file", bytes.NewReader(body), map[string]string{"Content-Type": "application/json"})
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var saved struct {
		Rev int64 `json:"rev"`
	}
	if err := json.NewDecoder(res.Body).Decode(&saved); err != nil {
		return err
	}
	fmt.Printf("stored %s (v%d)\n", path.Clean("/"+to), saved.Rev)
	return nil
}

func get(c config, args []string) error {
	if len(args) != 1 && len(args) != 2 {
		return errors.New("usage: persona get <path> [local file]")
	}
	name := path.Base(path.Clean("/" + args[0]))
	if len(args) == 2 {
		name = args[1]
		if info, err := os.Stat(name); err == nil && info.IsDir() {
			name = filepath.Join(name, path.Base(args[0]))
		}
	} else if _, err := os.Lstat(name); err == nil {
		return fmt.Errorf("%s exists here; name another local file", name)
	}
	return c.download("/api/file?"+url.Values{"path": {args[0]}}.Encode(), name)
}

func makeBackup(c config, args []string) error {
	name := "persona-" + time.Now().Format("2006-01-02") + ".personabackup"
	parts := ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--only" && i+1 < len(args):
			i++
			parts = args[i]
		case !strings.HasPrefix(args[i], "-"):
			name = args[i]
		default:
			return errors.New("usage: persona backup [file] [--only notes,files,vault]")
		}
	}
	return c.download("/api/backup?"+url.Values{"parts": {parts}}.Encode(), name)
}

// download saves an answer beside its target and moves it there when complete.
func (c config) download(route, name string) error {
	res, err := c.transfer(http.MethodGet, route, nil, nil)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	f, err := os.CreateTemp(filepath.Dir(name), ".persona-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	size, err := io.Copy(f, res.Body)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return fmt.Errorf("download not complete: %w", err)
	}
	if err := os.Rename(f.Name(), name); err != nil {
		return err
	}
	fmt.Printf("saved %s (%d bytes)\n", name, size)
	return nil
}
