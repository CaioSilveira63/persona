package server

import (
	"errors"
	"net/http"
	"time"
)

const (
	maxBackup    = 512 << 20
	transferTime = 10 * time.Minute
)

// webBackup sends a copy of the whole database. Vault values in it stay
// encrypted.
func (s *Server) webBackup(w http.ResponseWriter, r *http.Request, _ int64) {
	if err := s.store.Audit(r.Context(), webConn, "backup.download", ""); err != nil {
		serverError(w, err)
		return
	}
	http.NewResponseController(w).SetWriteDeadline(time.Now().Add(transferTime))
	err := s.cfg.Backups.Export(r.Context(), s.store, func(file string) error {
		w.Header().Set("Content-Type", "application/octet-stream")
		http.ServeFile(w, r, file)
		return nil
	})
	if err != nil {
		serverError(w, err)
	}
}

// webBackupRestore takes such a copy back. The server starts over to use it.
func (s *Server) webBackupRestore(w http.ResponseWriter, r *http.Request, _ int64) {
	control := http.NewResponseController(w)
	control.SetReadDeadline(time.Now().Add(transferTime))
	control.SetWriteDeadline(time.Now().Add(transferTime))
	err := s.cfg.Backups.StageFrom(r.Context(), http.MaxBytesReader(w, r.Body, maxBackup))
	if tooBig := new(http.MaxBytesError); errors.As(err, &tooBig) {
		fail(w, errors.New("the file is too big for a restore here; use the server's command line"))
		return
	}
	if err != nil {
		fail(w, errors.New("this file is not a backup this Persona can restore: "+err.Error()))
		return
	}
	writeJSON(w, http.StatusOK, Reply{})
	s.cfg.Restart()
}
