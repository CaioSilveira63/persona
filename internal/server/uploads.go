package server

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/CaioSilveira63/persona/internal/auth"
	"github.com/CaioSilveira63/persona/internal/bucket"
)

const (
	// pieceSize is what clients send at a time: proxies refuse large requests.
	pieceSize  = 16 << 20
	maxUploads = 16
	uploadIdle = time.Hour
	pieceTime  = 5 * time.Minute
)

var errNoUpload = errors.New("that upload does not exist or took too long; start again")

// uploads collects files that arrive in pieces.
type uploads struct {
	dir string
	mu  sync.Mutex
	all map[string]*upload
}

type upload struct {
	mu    sync.Mutex // one piece at a time
	file  string
	size  int64 // when complete
	have  int64
	touch time.Time // guarded by uploads.mu
}

func newUploads(dir string) *uploads { return &uploads{dir: dir, all: map[string]*upload{}} }

func (u *uploads) start(size int64) (string, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	pending := int64(0)
	for id, x := range u.all {
		if time.Since(x.touch) > uploadIdle && x.mu.TryLock() {
			os.Remove(x.file)
			delete(u.all, id)
			x.mu.Unlock()
			continue
		}
		pending += x.size
	}
	if len(u.all) >= maxUploads {
		return "", errors.New("too many uploads at once; wait for one to finish")
	}
	if err := os.MkdirAll(u.dir, 0o700); err != nil {
		return "", err
	}
	// It is copied when it is complete, so it needs its size twice.
	if room, err := bucket.Room(u.dir); err != nil {
		return "", err
	} else if size < 0 || size > (room-pending)/2 {
		return "", bucket.ErrNoRoom
	}
	id, _, err := auth.NewToken()
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp(u.dir, "upload-*")
	if err != nil {
		return "", err
	}
	u.all[id] = &upload{file: f.Name(), size: size, touch: time.Now()}
	return id, f.Close()
}

func (u *uploads) find(id string) (*upload, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	x := u.all[id]
	if x == nil {
		return nil, errNoUpload
	}
	x.touch = time.Now()
	return x, nil
}

// add appends a piece that starts at offset. A piece sent again after a failure
// replaces what arrived of it.
func (u *uploads) add(id string, offset int64, r io.Reader) error {
	x, err := u.find(id)
	if err != nil {
		return err
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if offset < 0 || offset > x.have {
		return errors.New("a piece of the upload is missing; start again")
	}
	f, err := os.OpenFile(x.file, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return err
	}
	n, err := io.Copy(f, io.LimitReader(r, x.size-offset+1))
	if err != nil {
		return err
	}
	if offset+n > x.size {
		return errors.New("the upload is larger than announced; start again")
	}
	x.have = offset + n
	return nil
}

// complete returns the file of a finished upload, which stays until drop.
func (u *uploads) complete(id string) (string, error) {
	x, err := u.find(id)
	if err != nil {
		return "", err
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.have != x.size {
		return "", errors.New("the upload is not complete; start again")
	}
	return x.file, nil
}

func (u *uploads) drop(id string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if x := u.all[id]; x != nil {
		os.Remove(x.file)
		delete(u.all, id)
	}
}

func (s *Server) uploadStart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Size int64 `json:"size"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	id, err := s.uploads.start(req.Size)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "piece": pieceSize})
}

func (s *Server) uploadPiece(w http.ResponseWriter, r *http.Request) {
	offset, err := strconv.ParseInt(r.URL.Query().Get("at"), 10, 64)
	if err == nil {
		http.NewResponseController(w).SetReadDeadline(time.Now().Add(pieceTime))
		http.NewResponseController(w).SetWriteDeadline(time.Now().Add(pieceTime))
		err = s.uploads.add(r.Header.Get(uploadHeader), offset, http.MaxBytesReader(w, r.Body, pieceSize))
	}
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, Reply{})
}

func (s *Server) uploadCancel(w http.ResponseWriter, r *http.Request) {
	s.uploads.drop(r.Header.Get(uploadHeader))
	writeJSON(w, http.StatusOK, Reply{})
}

// uploadHeader carries the id, which is a secret and stays out of addresses.
const uploadHeader = "X-Persona-Upload"
