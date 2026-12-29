// Package backup keeps copies of the database and puts one back.
package backup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/CaioSilveira63/persona/internal/store"
)

// Why a backup was made. It is part of the file name.
const (
	Daily         = "daily"
	Manual        = "manual"
	BeforeUpgrade = "before-upgrade"
	BeforeRestore = "before-restore"
)

const (
	stamp      = "2006-01-02T15-04-05Z"
	keepDays   = 7
	keepWeeks  = 4
	keepOthers = 5 // of each other kind
	unfinished = ".tmp"
)

var fileName = regexp.MustCompile(`^(\d{4}-\d\d-\d\dT\d\d-\d\d-\d\dZ)-(daily|manual|before-upgrade|before-restore)\.db$`)

// Backup describes one copy.
type Backup struct {
	Name string    `json:"name"`
	Kind string    `json:"kind"`
	At   time.Time `json:"at"`
	Size int64     `json:"size"`
}

// Backups is the folder with the copies of one database.
type Backups struct {
	db, dir string
	now     func() time.Time
	mu      sync.Mutex
}

// New keeps the copies of the database file db in dir.
func New(db, dir string) *Backups { return &Backups{db: db, dir: dir, now: time.Now} }

// Create copies the live database, checks the copy and drops the ones no longer
// worth keeping.
func (b *Backups) Create(ctx context.Context, db *store.Store, kind string) (Backup, error) {
	return b.add(ctx, kind, func(ctx context.Context, to string) error {
		if err := db.Snapshot(ctx, to); err != nil {
			return err
		}
		return store.Check(ctx, to)
	})
}

// Export hands use a fresh copy that is not kept.
func (b *Backups) Export(ctx context.Context, db *store.Store, use func(file string) error) error {
	if err := os.MkdirAll(b.dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(b.dir, "*"+unfinished)
	if err != nil {
		return err
	}
	f.Close()
	defer os.Remove(f.Name())
	if err := db.Snapshot(ctx, f.Name()); err != nil {
		return err
	}
	return use(f.Name())
}

func (b *Backups) add(ctx context.Context, kind string, write func(context.Context, string) error) (Backup, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := os.MkdirAll(b.dir, 0o700); err != nil {
		return Backup{}, err
	}
	at := b.now().UTC().Truncate(time.Second)
	name := at.Format(stamp) + "-" + kind + ".db"
	err := replace(ctx, filepath.Join(b.dir, name), write)
	if err != nil {
		return Backup{}, err
	}
	info, err := os.Stat(filepath.Join(b.dir, name))
	if err != nil {
		return Backup{}, err
	}
	return Backup{name, kind, at, info.Size()}, b.prune()
}

// replace writes a database beside target and moves it there once it is whole
// and on disk.
func replace(ctx context.Context, target string, write func(context.Context, string) error) error {
	f, err := os.CreateTemp(filepath.Dir(target), "*"+unfinished)
	if err != nil {
		return err
	}
	f.Close()
	defer os.Remove(f.Name())
	if err := write(ctx, f.Name()); err != nil {
		return err
	}
	if err := flush(f.Name()); err != nil {
		return err
	}
	return os.Rename(f.Name(), target)
}

func flush(file string) error {
	f, err := os.OpenFile(file, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}

// List returns the copies, newest first.
func (b *Backups) List() ([]Backup, error) {
	entries, err := os.ReadDir(b.dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var all []Backup
	for _, e := range entries {
		m := fileName.FindStringSubmatch(e.Name())
		if m == nil || !e.Type().IsRegular() {
			continue
		}
		at, err := time.Parse(stamp, m[1])
		if err != nil {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		all = append(all, Backup{m[0], m[2], at, info.Size()})
	}
	slices.SortStableFunc(all, func(a, b Backup) int { return b.At.Compare(a.At) })
	return all, nil
}

// Path finds a copy by name.
func (b *Backups) Path(name string) (string, error) {
	file := filepath.Join(b.dir, name)
	if fileName.MatchString(name) {
		if info, err := os.Lstat(file); err == nil && info.Mode().IsRegular() {
			return file, nil
		}
	}
	return "", fmt.Errorf("no backup named %q", name)
}

func (b *Backups) prune() error {
	all, err := b.List()
	if err != nil {
		return err
	}
	for _, old := range expired(all) {
		err = errors.Join(err, os.Remove(filepath.Join(b.dir, old.Name)))
	}
	return errors.Join(err, b.sweep())
}

// sweep removes copies a crash left unfinished.
func (b *Backups) sweep() error {
	entries, err := os.ReadDir(b.dir)
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), unfinished) {
			continue
		}
		if info, statErr := e.Info(); statErr == nil && b.now().Sub(info.ModTime()) > time.Hour {
			err = errors.Join(err, os.Remove(filepath.Join(b.dir, e.Name())))
		}
	}
	return err
}

// expired picks what to drop from a list sorted newest first: it keeps one copy
// a day for the last days that have one, then one a week, and a few of each
// other kind.
func expired(all []Backup) (drop []Backup) {
	days, weeks, others := map[string]bool{}, map[string]bool{}, map[string]int{}
	for _, x := range all {
		if x.Kind != Daily {
			if others[x.Kind]++; others[x.Kind] > keepOthers {
				drop = append(drop, x)
			}
			continue
		}
		day := x.At.Format(time.DateOnly)
		year, n := x.At.ISOWeek()
		week := fmt.Sprint(year, "-", n)
		switch {
		case !days[day] && len(days) < keepDays:
			days[day] = true
		case !days[day] && !weeks[week] && len(weeks) < keepWeeks:
			weeks[week] = true
		default:
			drop = append(drop, x)
		}
	}
	return drop
}
