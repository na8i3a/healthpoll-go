package main

import (
	"bufio"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"
)

const defaultTimeout = 3 * time.Second

// Endpoint describes one health check target from the INI file.
type Endpoint struct {
	Name    string
	URL     string
	Timeout time.Duration
}

// ParseEndpoints reads endpoint sections from r and validates each one.
func ParseEndpoints(r io.Reader) ([]Endpoint, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var endpoints []Endpoint
	current := Endpoint{}
	inSection := false
	seen := map[string]bool{}
	lineNo := 0

	flush := func() error {
		if !inSection {
			return nil
		}
		if current.URL == "" {
			return fmt.Errorf("section %q: missing url", current.Name)
		}
		parsed, err := url.Parse(current.URL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return fmt.Errorf("section %q: url must be absolute http or https", current.Name)
		}
		if current.Timeout <= 0 {
			return fmt.Errorf("section %q: timeout must be positive", current.Name)
		}
		endpoints = append(endpoints, current)
		return nil
	}

	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return nil, fmt.Errorf("line %d: malformed section", lineNo)
			}
			if err := flush(); err != nil {
				return nil, err
			}
			name := strings.TrimSpace(line[1 : len(line)-1])
			if name == "" {
				return nil, fmt.Errorf("line %d: empty section name", lineNo)
			}
			if seen[name] {
				return nil, fmt.Errorf("line %d: duplicate section %q", lineNo, name)
			}
			seen[name] = true
			current = Endpoint{Name: name, Timeout: defaultTimeout}
			inSection = true
			continue
		}
		if !inSection {
			return nil, fmt.Errorf("line %d: key outside section", lineNo)
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: expected key = value", lineNo)
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		switch key {
		case "url":
			current.URL = value
		case "timeout":
			duration, err := time.ParseDuration(value)
			if err != nil || duration <= 0 {
				return nil, fmt.Errorf("line %d: invalid timeout %q", lineNo, value)
			}
			current.Timeout = duration
		default:
			return nil, fmt.Errorf("line %d: unknown key %q", lineNo, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read endpoints: %w", err)
	}
	if err := flush(); err != nil {
		return nil, err
	}
	if len(endpoints) == 0 {
		return nil, fmt.Errorf("no endpoints configured")
	}
	return endpoints, nil
}
