package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// DeviceIdle is how long a signed-in device may stay unused before it must log
// in again.
const DeviceIdle = 90 * 24 * time.Hour

const maxDevices = 50

// Device is a browser signed in to the web UI; only the hash of its cookie is
// stored.
type Device struct {
	ID                int64
	Label             string
	Created, LastUsed time.Time
}

// AddDevice signs a device in, dropping idle ones and, when full, the one
// unused for longest.
func (s *Store) AddDevice(ctx context.Context, label string, hash []byte) error {
	now := s.Now()
	return s.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM devices WHERE last_used<=? OR id IN
			(SELECT id FROM devices ORDER BY last_used DESC, id DESC LIMIT -1 OFFSET ?)`,
			now.Add(-DeviceIdle).Unix(), maxDevices-1); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO devices(label,hash,created_at,last_used) VALUES(?,?,?,?)`,
			label, hash, now.Unix(), now.Unix())
		return err
	})
}

// UseDevice returns the signed-in device with this hash and marks it used.
func (s *Store) UseDevice(ctx context.Context, hash []byte) (int64, bool, error) {
	var id, used int64
	now := s.Now()
	err := s.db.QueryRowContext(ctx, `SELECT id,last_used FROM devices WHERE hash=? AND last_used>?`,
		hash, now.Add(-DeviceIdle).Unix()).Scan(&id, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err == nil && stale(used, now.Unix()) {
		_, err = s.db.ExecContext(ctx, `UPDATE devices SET last_used=? WHERE id=?`, now.Unix(), id)
	}
	return id, err == nil, err
}

// Devices lists signed-in devices, most recently used first.
func (s *Store) Devices(ctx context.Context) ([]Device, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,label,created_at,last_used FROM devices WHERE last_used>? ORDER BY last_used DESC, id DESC`,
		s.Now().Add(-DeviceIdle).Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Device
	for rows.Next() {
		var d Device
		var c, u int64
		if err := rows.Scan(&d.ID, &d.Label, &c, &u); err != nil {
			return nil, err
		}
		d.Created, d.LastUsed = time.Unix(c, 0).UTC(), time.Unix(u, 0).UTC()
		out = append(out, d)
	}
	return out, rows.Err()
}

// RemoveDevice signs one device out.
func (s *Store) RemoveDevice(ctx context.Context, id int64) (bool, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM devices WHERE id=?`, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
