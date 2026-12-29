package main

import (
	"context"
	"encoding/json"
	"os"
)

// Job is one posting, normalised across sources.
type Job struct {
	Source   string   `json:"source"`
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Company  string   `json:"company"`
	URL      string   `json:"url"`
	Location string   `json:"location"`
	Salary   string   `json:"salary,omitempty"`
	Tags     []string `json:"tags,omitempty"`

	Score int    `json:"-"` // computed match score
	Why   string `json:"-"` // short reason, shown in the digest
}

// Key uniquely identifies a posting for deduplication.
func (j Job) Key() string { return j.Source + "|" + j.ID }

// Source fetches postings from one job board.
type Source interface {
	Name() string
	Fetch(ctx context.Context) ([]Job, error)
}

// Seen remembers which postings have already been reported, so a morning
// digest only ever shows jobs that are new since the last run.
type Seen struct {
	path string
	M    map[string]string `json:"seen"` // key -> first-seen date (YYYY-MM-DD)
}

func loadSeen(path string) *Seen {
	s := &Seen{path: path, M: map[string]string{}}
	b, err := os.ReadFile(path)
	if err == nil {
		_ = json.Unmarshal(b, s)
		if s.M == nil {
			s.M = map[string]string{}
		}
	}
	return s
}

func (s *Seen) has(k string) bool { _, ok := s.M[k]; return ok }

func (s *Seen) add(k, day string) { s.M[k] = day }

func (s *Seen) save() error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, b, 0o644)
}
