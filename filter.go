package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Tune the hunt here. The scan targets senior full-stack / platform / backend
// roles, remote-friendly, paying at or above the floor.
const (
	minScore      = 5     // a job must score at least this to be reported
	salaryFloorYr = 24000 // $2,000/mo ~= $24k/yr
	maxReport     = 25    // cap the morning digest so it stays readable
)

var roleKW = []string{"senior", "sr.", "sr ", "lead", "staff", "principal"}

var stackKW = []string{
	"typescript", "node", "nestjs", "react", "next.js", "nextjs",
	"kubernetes", "k8s", "devops", "sre", "platform", "golang", "rust",
	"backend", "back-end", "back end", "full stack", "full-stack", "fullstack",
	"postgres", "graphql", "flutter", "microservice", "distributed",
	"terraform", "aws", "gcp", "observability",
}

var junkKW = []string{
	"junior", "intern", "internship", "entry level", "entry-level", "graduate", "trainee",
	"public relations", "recruiter", "designer", "account executive", "marketing",
	"data scientist", "sales ", "copywriter", "content ",
}

var numRe = regexp.MustCompile(`[\d][\d.,]*`)

// score rates a job and records why. A negative score means "drop it".
func score(j *Job) {
	hay := strings.ToLower(j.Title + " " + strings.Join(j.Tags, " ") + " " + j.Location + " " + j.Salary)
	title := strings.ToLower(j.Title)

	for _, k := range junkKW {
		if strings.Contains(title, k) {
			j.Score = -100
			return
		}
	}

	s := 0
	var why []string

	for _, k := range roleKW {
		if strings.Contains(title, k) {
			s += 3
			why = append(why, "senior")
			break
		}
	}

	hits := map[string]bool{}
	for _, k := range stackKW {
		if strings.Contains(hay, k) {
			hits[canon(k)] = true
		}
	}
	s += len(hits) * 2
	if len(hits) > 0 {
		why = append(why, fmt.Sprintf("%d stack", len(hits)))
	}

	if strings.Contains(hay, "remote") {
		s += 2
		why = append(why, "remote")
	}

	if yr := parseSalaryUSD(j.Salary); yr >= salaryFloorYr {
		s += 3
		why = append(why, fmt.Sprintf("$%dk+", yr/1000))
	}

	j.Score = s
	j.Why = strings.Join(why, " · ")
}

// canon collapses synonyms so "node"/"nestjs" or "back-end"/"backend" don't
// each count separately.
func canon(k string) string {
	switch k {
	case "node", "nestjs":
		return "node"
	case "next.js", "nextjs":
		return "next"
	case "back-end", "back end", "backend":
		return "backend"
	case "full stack", "full-stack", "fullstack":
		return "fullstack"
	case "k8s", "kubernetes":
		return "k8s"
	}
	return k
}

// parseSalaryUSD makes a rough yearly-USD estimate from a free-text salary.
// Unknown or unparseable salaries return 0 (the job is kept, just not boosted).
func parseSalaryUSD(s string) int {
	if s == "" {
		return 0
	}
	low := strings.ToLower(s)
	nums := numRe.FindAllString(low, -1)
	best := 0
	for _, n := range nums {
		clean := strings.ReplaceAll(n, ",", "")
		f, err := strconv.ParseFloat(clean, 64)
		if err != nil {
			continue
		}
		v := int(f)
		// "120k" style
		if idx := strings.Index(low, n); idx >= 0 && idx+len(n) < len(low) && low[idx+len(n)] == 'k' {
			v *= 1000
		}
		if v > best {
			best = v
		}
	}
	switch {
	case strings.Contains(low, "hour") || strings.Contains(low, "/hr"):
		best *= 2000 // ~ full-time hours per year
	case strings.Contains(low, "month") || strings.Contains(low, "/mo"):
		best *= 12
	}
	return best
}
