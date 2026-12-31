package server

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/CaioSilveira63/persona/internal/commands"
	"github.com/CaioSilveira63/persona/internal/store"
)

// putFile stores a complete upload in the tree.
func (s *Server) putFile(w http.ResponseWriter, r *http.Request, conn string) {
	var req struct {
		Path    string `json:"path"`
		Upload  string `json:"upload"`
		Version int64  `json:"version"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	http.NewResponseController(w).SetWriteDeadline(time.Now().Add(pieceTime))
	rev, err := s.takeUpload(r, req.Path, req.Upload, req.Version, conn)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"rev": rev})
}

func (s *Server) takeUpload(r *http.Request, path, id string, version int64, conn string) (int64, error) {
	name, err := s.uploads.complete(id)
	if err != nil {
		return 0, err
	}
	defer s.uploads.drop(id)
	f, err := os.Open(name)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return s.app.PutFile(r.Context(), path, f, version, conn)
}

// sendFile answers with the bytes of a stored file. Only images and PDFs are
// ever shown by the browser: anything else could run inside Persona.
func (s *Server) sendFile(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	version, _ := strconv.ParseInt(q.Get("version"), 10, 64)
	name, blob, body, err := s.app.OpenFile(r.Context(), q.Get("path"), version)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, Reply{Error: err.Error()})
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	defer body.Close()
	h := w.Header()
	pdf := blob.Type == "application/pdf"
	shown := q.Get("download") == "" && (pdf || commands.IsImage(blob.Type))
	kind, how := "application/octet-stream", "attachment"
	if shown {
		kind, how = blob.Type, "inline"
	}
	if shown && pdf {
		// What the browser's own viewer needs.
		h.Set("Content-Security-Policy", "default-src 'none'; object-src 'self'; style-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'")
	}
	h.Set("Content-Type", kind)
	h.Set("Content-Disposition", mime.FormatMediaType(how, map[string]string{"filename": name}))
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Cache-Control", "private, no-cache")
	h.Set("ETag", `"`+blob.Hash+`"`)
	http.ServeContent(slowly(w), r, "", time.Time{}, body)
}

// patient lets a long download go on for as long as it moves.
type patient struct {
	http.ResponseWriter
	control *http.ResponseController
}

func slowly(w http.ResponseWriter) *patient {
	return &patient{w, http.NewResponseController(w)}
}

func (p *patient) Write(b []byte) (int, error) {
	p.control.SetWriteDeadline(time.Now().Add(time.Minute))
	return p.ResponseWriter.Write(b)
}

// stream sends a file made on the way. A failure cuts the connection, so the
// other side does not take a part for the whole.
func stream(w http.ResponseWriter, kind, name string, write func(io.Writer) error) {
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	if err := write(slowly(w)); err != nil {
		logStream(err)
		panic(http.ErrAbortHandler)
	}
}

func (s *Server) export(w http.ResponseWriter, r *http.Request, conn string) {
	write, err := s.app.Export(r.Context(), conn)
	if err != nil {
		serverError(w, err)
		return
	}
	stream(w, "application/zip", fmt.Sprintf("persona-%s.zip", time.Now().Format("2006-01-02")), write)
}
