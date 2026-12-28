// Package project defines project.json, the file that makes its folder a project.
package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
	_ "time/tzdata" // the production image has no time zone data
)

// Status values of a project and of a task, the default one first.
var (
	Statuses     = []string{"active", "paused", "done"}
	TaskStatuses = []string{"open", "done", "dropped"}
	Priorities   = []string{"high", "normal", "low"}
)

// Project is the content of a project.json.
type Project struct {
	Description  string     `json:"description"`
	Status       string     `json:"status"`
	Now          *Now       `json:"now,omitempty"`
	Repos        []Label    `json:"repos,omitempty"`
	DevLocations []Label    `json:"dev_locations,omitempty"`
	Tasks        []Task     `json:"tasks,omitempty"`
	Decisions    []Decision `json:"decisions,omitempty"`
}

// Now says where the project stands, and since when.
type Now struct {
	At   string `json:"at"`
	Text string `json:"text"`
}

// Label is a named value.
type Label struct {
	Label string `json:"label"`
	Value string `json:"value,omitempty"`
}

// Task is one item of the backlog. Created identifies it within the project.
type Task struct {
	Created     string `json:"created"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Priority    string `json:"priority"`
	Status      string `json:"status"`
}

// Decision is identified by Created within the project.
type Decision struct {
	Created string `json:"created"`
	Text    string `json:"text"`
}

const stampLayout = "2006-01-02T15:04:05"

// Zone is the user's time zone, from the TZ variable; UTC when unset or unknown.
var Zone = func() *time.Location {
	loc, err := time.LoadLocation(os.Getenv("TZ"))
	if err != nil {
		return time.UTC
	}
	return loc
}()

// Stamp renders a moment in the user's time zone.
func Stamp(t time.Time) string { return t.In(Zone).Format(stampLayout) }

// Unique returns the stamp of t, moved forward by whole seconds while taken.
func Unique(t time.Time, taken func(string) bool) string {
	for taken(Stamp(t)) {
		t = t.Add(time.Second)
	}
	return Stamp(t)
}

// Parse reads the content of a project.json.
func Parse(content string) (Project, error) {
	var p Project
	if err := json.Unmarshal([]byte(content), &p); err != nil {
		return p, errors.New("project.json is not readable; bring back an earlier version with history and restore")
	}
	return p, nil
}

// Encode renders p as stored: one field per line, so grep shows whole values.
func (p Project) Encode() (string, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(p); err != nil {
		return "", fmt.Errorf("encode project.json: %w", err)
	}
	return b.String(), nil
}

// MapTexts applies fn to every free text of p.
func (p *Project) MapTexts(fn func(string) string) {
	p.Description = fn(p.Description)
	if p.Now != nil {
		p.Now.Text = fn(p.Now.Text)
	}
	for _, list := range [][]Label{p.Repos, p.DevLocations} {
		for i := range list {
			list[i].Value = fn(list[i].Value)
		}
	}
	for i := range p.Tasks {
		p.Tasks[i].Title = fn(p.Tasks[i].Title)
		p.Tasks[i].Description = fn(p.Tasks[i].Description)
	}
	for i := range p.Decisions {
		p.Decisions[i].Text = fn(p.Decisions[i].Text)
	}
}
