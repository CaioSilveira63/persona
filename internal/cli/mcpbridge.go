package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

// bridge relays MCP over stdio to the server, so agent hosts never store the
// token in their own settings.
func bridge(c config, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64<<10), 2<<20)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var msg struct {
			ID json.RawMessage `json:"id"`
		}
		json.Unmarshal(line, &msg)
		status, data, err := c.call(http.MethodPost, "/mcp", line)
		if err == nil && status == http.StatusAccepted {
			continue
		}
		if err == nil && status != http.StatusOK {
			err = failure(status, data)
		}
		if err != nil {
			if msg.ID == nil {
				continue
			}
			data, _ = json.Marshal(map[string]any{"jsonrpc": "2.0", "id": msg.ID,
				"error": map[string]any{"code": -32000, "message": "persona: " + err.Error()}})
		}
		if _, err := out.Write(append(bytes.TrimSpace(data), '\n')); err != nil {
			return err
		}
	}
	return scanner.Err()
}
