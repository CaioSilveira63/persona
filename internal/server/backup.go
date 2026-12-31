package server

import (
	"context"
	"database/sql"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/CaioSilveira63/persona/internal/backup"
	"github.com/CaioSilveira63/persona/internal/store"
)

func logStream(err error) { log.Printf("download interrupted: %v", err) }

// restoring is the one restore that may be running. It can outlast any request.
type restoring struct {
	mu      sync.Mutex
	running bool
	done    bool
	err     string
}

// prepareBackup makes a backup, or answers why not and returns nil.
func (s *Server) prepareBackup(w http.ResponseWriter, r *http.Request, parts string) *backup.Backup {
	http.NewResponseController(w).SetWriteDeadline(time.Now().Add(pieceTime))
	if !s.making.TryLock() {
		http.Error(w, "another backup is being made", http.StatusServiceUnavailable)
		return nil
	}
	defer s.making.Unlock()
	chosen, err := store.ParseParts(parts)
	if err != nil {
		fail(w, err)
		return nil
	}
	b, err := backup.Prepare(r.Context(), s.app, s.cfg.WorkDir, chosen)
	if err != nil {
		fail(w, err)
		return nil
	}
	return b
}

// apiBackup makes a backup and sends it at once.
func (s *Server) apiBackup(w http.ResponseWriter, r *http.Request, conn string) {
	parts := r.URL.Query().Get("parts")
	if b := s.prepareBackup(w, r, parts); b != nil {
		s.sendBackup(w, r, b, parts, conn)
	}
}

// sendBackup sends a backup. Nothing of it stays here.
func (s *Server) sendBackup(w http.ResponseWriter, r *http.Request, b *backup.Backup, parts, conn string) {
	defer b.Close()
	if err := s.store.Audit(r.Context(), conn, "backup.download", parts); err != nil {
		serverError(w, err)
		return
	}
	stream(w, "application/octet-stream", b.Name(), func(out io.Writer) error { return b.Write(r.Context(), out) })
	if err := s.store.BackedUp(context.WithoutCancel(r.Context())); err != nil {
		log.Printf("the date of the backup was not kept: %v", err)
	}
}

// prepared is a backup waiting for the browser to download it. Making it apart
// lets the page show what went wrong.
type prepared struct {
	mu     sync.Mutex
	backup *backup.Backup
	parts  string
}

// put replaces the one waiting, and forgets it when it is not picked up.
func (p *prepared) put(b *backup.Backup, parts string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.backup != nil {
		p.backup.Close()
	}
	p.backup, p.parts = b, parts
	time.AfterFunc(pieceTime, func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.backup == b {
			b.Close()
			p.backup = nil
		}
	})
}

func (p *prepared) take() (*backup.Backup, string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	b := p.backup
	p.backup = nil
	return b, p.parts
}

func (s *Server) webBackupMake(w http.ResponseWriter, r *http.Request, _ int64) {
	var req struct {
		Parts string `json:"parts"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if b := s.prepareBackup(w, r, req.Parts); b != nil {
		s.ready.put(b, req.Parts)
		writeJSON(w, http.StatusOK, Reply{})
	}
}

func (s *Server) webBackup(w http.ResponseWriter, r *http.Request, _ int64) {
	b, parts := s.ready.take()
	if b == nil {
		http.Error(w, "make the backup again in Settings", http.StatusNotFound)
		return
	}
	s.sendBackup(w, r, b, parts, webConn)
}

// webBackupCheck says whether an uploaded backup needs a password and, with the
// right one, what it holds.
func (s *Server) webBackupCheck(w http.ResponseWriter, r *http.Request, _ int64) {
	var req struct {
		Upload   string `json:"upload"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	file, err := s.uploads.complete(req.Upload)
	if err != nil {
		fail(w, err)
		return
	}
	locked, err := backup.NeedsPassword(file)
	if err != nil {
		fail(w, err)
		return
	}
	if locked && req.Password == "" {
		writeJSON(w, http.StatusOK, map[string]bool{"locked": true})
		return
	}
	m, err := backup.Inspect(file, req.Password)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

// webBackupRestore starts a restore; webBackupStatus tells how it went.
func (s *Server) webBackupRestore(w http.ResponseWriter, r *http.Request, _ int64) {
	var req struct {
		Upload   string      `json:"upload"`
		Password string      `json:"password"`
		Parts    store.Parts `json:"parts"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	file, err := s.uploads.complete(req.Upload)
	if err != nil {
		fail(w, err)
		return
	}
	s.restore.mu.Lock()
	defer s.restore.mu.Unlock()
	if s.restore.running {
		http.Error(w, "a restore is already running", http.StatusConflict)
		return
	}
	s.restore.running, s.restore.done, s.restore.err = true, false, ""
	go func() {
		defer s.uploads.drop(req.Upload)
		err := backup.Restore(s.cfg.Context, s.app, s.cfg.WorkDir, file, req.Password, req.Parts, webConn)
		s.restore.mu.Lock()
		defer s.restore.mu.Unlock()
		s.restore.running, s.restore.done = false, err == nil
		if err != nil {
			log.Printf("backup not restored: %v", err)
			s.restore.err = err.Error()
		}
	}()
	writeJSON(w, http.StatusOK, Reply{})
}

func (s *Server) webBackupStatus(w http.ResponseWriter, _ *http.Request, _ int64) {
	s.restore.mu.Lock()
	defer s.restore.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"running": s.restore.running, "done": s.restore.done, "error": s.restore.err})
}

type webStorage struct {
	Limits     store.Limits `json:"limits"`
	Used       int64        `json:"used"`
	LastBackup *time.Time   `json:"last_backup"`
	CanBackup  bool         `json:"can_backup"`
}

// webStorageInfo is what Settings shows about files and backups.
func (s *Server) webStorageInfo(w http.ResponseWriter, r *http.Request, _ int64) {
	var out webStorage
	ctx := r.Context()
	_, ok, err := s.store.BackupKey(ctx)
	if err == nil {
		out.CanBackup = ok
		err = s.read(ctx, func(tx *sql.Tx) (err error) {
			if out.Limits, err = s.store.Limits(ctx, tx); err != nil {
				return err
			}
			if out.Used, err = s.store.BlobSpace(ctx, tx); err != nil {
				return err
			}
			last, err := s.store.LastBackup(ctx, tx)
			if !last.IsZero() {
				out.LastBackup = &last
			}
			return err
		})
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) webStorageSet(w http.ResponseWriter, r *http.Request, _ int64) {
	var req store.Limits
	if !readJSON(w, r, &req) {
		return
	}
	if err := s.store.SetLimits(r.Context(), req); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, Reply{})
}
