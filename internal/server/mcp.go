package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
)

var protocolVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

// Version is reported to clients. Release builds set it to their tag.
var Version = "dev"

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

func rpcReply(w http.ResponseWriter, id json.RawMessage, result any, e *rpcError) {
	if id == nil {
		id = json.RawMessage("null")
	}
	writeJSON(w, http.StatusOK, rpcResponse{"2.0", id, result, e})
}

// mcp is a stateless Streamable HTTP endpoint answering with plain JSON.
func (s *Server) mcp(w http.ResponseWriter, r *http.Request, conn string) {
	if o := r.Header.Get("Origin"); o != "" && o != s.cfg.BaseURL {
		http.Error(w, "forbidden origin", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req rpcRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		rpcReply(w, nil, nil, &rpcError{-32700, "parse error (batches are not supported)"})
		return
	}
	if req.ID == nil { // notification
		w.WriteHeader(http.StatusAccepted)
		return
	}
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		json.Unmarshal(req.Params, &p)
		if !slices.Contains(protocolVersions, p.ProtocolVersion) {
			p.ProtocolVersion = protocolVersions[0]
		}
		rpcReply(w, req.ID, map[string]any{
			"protocolVersion": p.ProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "persona", "version": Version},
			"instructions":    instructions,
		}, nil)
	case "ping":
		rpcReply(w, req.ID, map[string]any{}, nil)
	case "tools/list":
		rpcReply(w, req.ID, toolsReply, nil)
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			rpcReply(w, req.ID, nil, &rpcError{-32602, "bad params"})
			return
		}
		text, image, err := s.callTool(r.Context(), p.Name, p.Arguments, conn)
		if errors.Is(err, errUnknownTool) {
			rpcReply(w, req.ID, nil, &rpcError{-32602, "unknown tool; use read, run, write or edit"})
			return
		}
		if err != nil && text == "" {
			text = "error: " + err.Error()
		}
		content := []map[string]string{{"type": "text", "text": text}}
		if image != nil {
			content = append(content, map[string]string{"type": "image", "data": image.Data, "mimeType": image.Type})
		}
		rpcReply(w, req.ID, map[string]any{
			"content": content,
			"isError": err != nil,
		}, nil)
	default:
		rpcReply(w, req.ID, nil, &rpcError{-32601, "method not found"})
	}
}
