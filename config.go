package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Endpoint is one named health URL loaded from the config file.
type Endpoint struct {
	Name string
	URL  string
}

// ParseConfig reads name = url pairs from path, skipping blank lines and
// comments. Malformed lines abort the load so typos fail before any request.
func ParseConfig(path string) ([]Endpoint, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var out []Endpoint
	sc := bufio.NewScanner(f)
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		name, url, ok := strings.Cut(text, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: expected name = url", line)
		}
		name = strings.TrimSpace(name)
		url = strings.TrimSpace(url)
		if name == "" || url == "" {
			return nil, fmt.Errorf("line %d: empty name or url", line)
		}
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			return nil, fmt.Errorf("line %d: unsupported scheme", line)
		}
		out = append(out, Endpoint{Name: name, URL: url})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no endpoints in %s", path)
	}
	return out, nil
}
