package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPollerHealthy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	p := NewPoller(time.Second)
	results := p.Poll(context.Background(), []Endpoint{{Name: "api", URL: srv.URL}})
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if !results[0].OK() {
		t.Fatalf("expected healthy, status=%d err=%v", results[0].Status, results[0].Err)
	}
}

func TestPollerFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	p := NewPoller(time.Second)
	results := p.Poll(context.Background(), []Endpoint{{Name: "api", URL: srv.URL}})
	if results[0].OK() {
		t.Fatal("expected a failing probe")
	}
	ok, bad := Summary(results)
	if ok != 0 || bad != 1 {
		t.Fatalf("summary = %d ok / %d bad, want 0/1", ok, bad)
	}
}

func TestPollerTimeout(t *testing.T) {
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-block
	}))
	defer srv.Close()
	defer close(block)

	p := NewPoller(20 * time.Millisecond)
	results := p.Poll(context.Background(), []Endpoint{{Name: "slow", URL: srv.URL}})
	if results[0].Err == nil {
		t.Fatal("expected a timeout error")
	}
	if results[0].OK() {
		t.Fatal("a timed out probe must not count as healthy")
	}
}

func TestPollerKeepsOrder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()

	eps := []Endpoint{
		{Name: "alpha", URL: srv.URL},
		{Name: "beta", URL: srv.URL},
		{Name: "gamma", URL: srv.URL},
	}
	results := NewPoller(time.Second).Poll(context.Background(), eps)
	for i, ep := range eps {
		if results[i].Name != ep.Name {
			t.Fatalf("index %d = %q, want %q", i, results[i].Name, ep.Name)
		}
	}
}

func TestFormatTable(t *testing.T) {
	out := FormatTable([]Result{{
		Name:    "api",
		URL:     "http://127.0.0.1/health",
		Status:  http.StatusOK,
		Latency: 12 * time.Millisecond,
	}})
	for _, want := range []string{"ENDPOINT", "STATUS", "LATENCY", "api", "200 ok"} {
		if !strings.Contains(out, want) {
			t.Fatalf("table missing %q:\n%s", want, out)
		}
	}
}
