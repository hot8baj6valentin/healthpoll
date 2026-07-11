package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "endpoints.ini")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestParseConfig(t *testing.T) {
	body := "# local probes\napi = http://127.0.0.1:8080/health\n\nweb = https://127.0.0.1:9090/healthz\n"
	eps, err := ParseConfig(writeTempConfig(t, body))
	if err != nil {
		t.Fatal(err)
	}
	if len(eps) != 2 {
		t.Fatalf("got %d endpoints, want 2", len(eps))
	}
	if eps[0].Name != "api" || eps[0].URL != "http://127.0.0.1:8080/health" {
		t.Fatalf("unexpected first endpoint: %+v", eps[0])
	}
	if eps[1].Name != "web" || eps[1].URL != "https://127.0.0.1:9090/healthz" {
		t.Fatalf("unexpected second endpoint: %+v", eps[1])
	}
}

func TestParseConfigRejects(t *testing.T) {
	cases := map[string]string{
		"missing separator": "api http://127.0.0.1/health\n",
		"bad scheme":        "api = ftp://127.0.0.1/health\n",
		"empty value":       "api =\n",
		"only comments":     "# nothing here\n\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseConfig(writeTempConfig(t, body)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestParseConfigMissingFile(t *testing.T) {
	if _, err := ParseConfig(filepath.Join(t.TempDir(), "absent.ini")); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}
