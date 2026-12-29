package main

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

const userAgent = "jobscan/1.0 (personal job search)"

// get performs a context-aware GET and returns the body.
func get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json, application/xml, text/xml, */*")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

// ---- RemoteOK (JSON API) --------------------------------------------------

type remoteOK struct{}

func (remoteOK) Name() string { return "remoteok" }

func (remoteOK) Fetch(ctx context.Context) ([]Job, error) {
	b, err := get(ctx, "https://remoteok.com/api")
	if err != nil {
		return nil, err
	}
	var raw []struct {
		ID        any      `json:"id"`
		Position  string   `json:"position"`
		Company   string   `json:"company"`
		URL       string   `json:"url"`
		Location  string   `json:"location"`
		Tags      []string `json:"tags"`
		SalaryMin int      `json:"salary_min"`
		SalaryMax int      `json:"salary_max"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	var jobs []Job
	for _, r := range raw {
		if r.Position == "" { // first element is a legal notice
			continue
		}
		sal := ""
		if r.SalaryMax > 0 {
			sal = fmt.Sprintf("$%d–%d/yr", r.SalaryMin, r.SalaryMax)
		}
		jobs = append(jobs, Job{
			Source:   "remoteok",
			ID:       fmt.Sprint(r.ID),
			Title:    r.Position,
			Company:  r.Company,
			URL:      r.URL,
			Location: firstNonEmpty(r.Location, "Remote"),
			Salary:   sal,
			Tags:     r.Tags,
		})
	}
	return jobs, nil
}

// ---- Remotive (JSON API) --------------------------------------------------

type remotive struct{}

func (remotive) Name() string { return "remotive" }

func (remotive) Fetch(ctx context.Context) ([]Job, error) {
	b, err := get(ctx, "https://remotive.com/api/remote-jobs?category=software-dev&limit=200")
	if err != nil {
		return nil, err
	}
	var doc struct {
		Jobs []struct {
			ID       int      `json:"id"`
			Title    string   `json:"title"`
			Company  string   `json:"company_name"`
			URL      string   `json:"url"`
			Location string   `json:"candidate_required_location"`
			Salary   string   `json:"salary"`
			Tags     []string `json:"tags"`
		} `json:"jobs"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	var jobs []Job
	for _, r := range doc.Jobs {
		jobs = append(jobs, Job{
			Source:   "remotive",
			ID:       strconv.Itoa(r.ID),
			Title:    r.Title,
			Company:  r.Company,
			URL:      r.URL,
			Location: firstNonEmpty(r.Location, "Remote"),
			Salary:   r.Salary,
			Tags:     r.Tags,
		})
	}
	return jobs, nil
}

// ---- We Work Remotely (RSS) ----------------------------------------------

type wwr struct{ category string }

func (w wwr) Name() string { return "wwr/" + w.category }

func (w wwr) Fetch(ctx context.Context) ([]Job, error) {
	b, err := get(ctx, "https://weworkremotely.com/categories/"+w.category+".rss")
	if err != nil {
		return nil, err
	}
	var doc struct {
		Items []struct {
			Title  string `xml:"title"`
			Link   string `xml:"link"`
			Region string `xml:"region"`
			GUID   string `xml:"guid"`
		} `xml:"channel>item"`
	}
	if err := xml.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	var jobs []Job
	for _, it := range doc.Items {
		company, title := it.Title, it.Title
		if i := strings.Index(it.Title, ": "); i > 0 { // "Company: Role"
			company, title = it.Title[:i], it.Title[i+2:]
		}
		id := it.GUID
		if id == "" {
			id = it.Link
		}
		jobs = append(jobs, Job{
			Source:   "wwr",
			ID:       id,
			Title:    strings.TrimSpace(title),
			Company:  strings.TrimSpace(company),
			URL:      it.Link,
			Location: firstNonEmpty(it.Region, "Remote"),
		})
	}
	return jobs, nil
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}
