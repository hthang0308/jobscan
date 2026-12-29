// jobscan fetches senior software-engineer postings from several remote job
// boards, keeps the ones that match a senior full-stack / platform / backend
// profile, drops anything already reported, and prints a short digest of what
// is new. run.sh delivers that digest to Telegram each morning.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func main() {
	day := time.Now().Format("2006-01-02")

	exe, _ := os.Executable()
	base := filepath.Dir(exe)
	if wd, err := os.Getwd(); err == nil {
		base = wd // run.sh runs us from the repo dir
	}
	seenPath := filepath.Join(base, "data", "seen.json")
	_ = os.MkdirAll(filepath.Dir(seenPath), 0o755)
	seen := loadSeen(seenPath)

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	sources := []Source{
		remoteOK{},
		remotive{},
		wwr{"remote-full-stack-programming-jobs"},
		wwr{"remote-back-end-programming-jobs"},
		wwr{"remote-devops-sysadmin-jobs"},
	}

	// Fetch every source concurrently; one slow or failing board never blocks
	// the others.
	type result struct {
		name string
		jobs []Job
		err  error
	}
	ch := make(chan result, len(sources))
	for _, s := range sources {
		s := s
		go func() {
			jobs, err := s.Fetch(ctx)
			ch <- result{s.Name(), jobs, err}
		}()
	}

	var all []Job
	for range sources {
		r := <-ch
		if r.err != nil {
			fmt.Fprintf(os.Stderr, "[%s] warn %s: %v\n", day, r.name, r.err)
			continue
		}
		all = append(all, r.jobs...)
		fmt.Fprintf(os.Stderr, "[%s] %s: %d\n", day, r.name, len(r.jobs))
	}

	// Score, drop seen + low scorers, keep the best.
	var fresh []Job
	for _, j := range all {
		if seen.has(j.Key()) {
			continue
		}
		score(&j)
		if j.Score >= minScore {
			fresh = append(fresh, j)
		}
		seen.add(j.Key(), day) // mark seen even if below threshold, so it won't resurface
	}
	if err := seen.save(); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] seen save: %v\n", day, err)
	}

	sort.SliceStable(fresh, func(i, k int) bool { return fresh[i].Score > fresh[k].Score })
	if len(fresh) > maxReport {
		fresh = fresh[:maxReport]
	}

	if len(fresh) == 0 {
		fmt.Fprintf(os.Stderr, "[%s] no new matches\n", day)
		return // empty stdout => run.sh sends nothing
	}

	fmt.Print(digest(day, fresh))
}

// digest renders the Telegram message.
func digest(day string, jobs []Job) string {
	var b strings.Builder
	fmt.Fprintf(&b, "🔎 Job scan %s — %d việc mới\n\n", day, len(jobs))
	for i, j := range jobs {
		loc := j.Location
		if loc == "" {
			loc = "Remote"
		}
		fmt.Fprintf(&b, "%d. %s — %s\n", i+1, j.Title, j.Company)
		line := loc
		if j.Salary != "" {
			line += " · " + j.Salary
		}
		if j.Why != "" {
			line += " · " + j.Why
		}
		fmt.Fprintf(&b, "   %s\n   %s\n\n", line, j.URL)
	}
	b.WriteString("— lọc senior full-stack/platform/backend, remote, $2k+. Chỉ báo việc mới.")
	return b.String()
}
