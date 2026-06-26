package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Result is one probe of one endpoint.
type Result struct {
	Name    string
	URL     string
	Status  int
	Latency time.Duration
	Err     error
}

// OK reports whether the probe came back with a 2xx or 3xx status.
func (r Result) OK() bool {
	return r.Err == nil && r.Status >= 200 && r.Status < 400
}

// Poller probes endpoints with a bounded number of in-flight requests.
type Poller struct {
	Client      *http.Client
	Concurrency int
}

// NewPoller builds a poller with a per-request timeout.
func NewPoller(timeout time.Duration) *Poller {
	return &Poller{
		Client:      &http.Client{Timeout: timeout},
		Concurrency: 8,
	}
}

// Poll runs one round and returns results in the same order as endpoints.
func (p *Poller) Poll(ctx context.Context, endpoints []Endpoint) []Result {
	results := make([]Result, len(endpoints))
	sem := make(chan struct{}, p.Concurrency)
	var wg sync.WaitGroup

	for i, ep := range endpoints {
		wg.Add(1)
		go func(i int, ep Endpoint) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = p.probe(ctx, ep)
		}(i, ep)
	}
	wg.Wait()
	return results
}

func (p *Poller) probe(ctx context.Context, ep Endpoint) Result {
	start := time.Now()
	res := Result{Name: ep.Name, URL: ep.URL}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ep.URL, nil)
	if err != nil {
		res.Err = err
		res.Latency = time.Since(start)
		return res
	}
	resp, err := p.Client.Do(req)
	res.Latency = time.Since(start)
	if err != nil {
		res.Err = err
		return res
	}
	defer resp.Body.Close()
	res.Status = resp.StatusCode
	return res
}

// FormatTable renders results as an aligned status table.
func FormatTable(results []Result) string {
	width := len("ENDPOINT")
	for _, r := range results {
		if len(r.Name) > width {
			width = len(r.Name)
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%-*s  %-6s  %-8s  %s\n", width, "ENDPOINT", "STATUS", "LATENCY", "DETAIL")
	for _, r := range results {
		status := "ERR"
		detail := "-"
		if r.Err != nil {
			detail = r.Err.Error()
		} else {
			status = fmt.Sprintf("%d", r.Status)
			if r.OK() {
				status += " ok"
			}
		}
		fmt.Fprintf(&b, "%-*s  %-6s  %-8s  %s\n", width, r.Name, status, r.Latency.Round(time.Millisecond), detail)
	}
	return b.String()
}

// Summary counts healthy and failing results.
func Summary(results []Result) (ok, bad int) {
	for _, r := range results {
		if r.OK() {
			ok++
		} else {
			bad++
		}
	}
	return ok, bad
}
