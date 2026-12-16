package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPollSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "ok")
	}))
	defer server.Close()

	result := Poll(context.Background(), server.Client(), Endpoint{Name: "backup-primary", URL: server.URL, Timeout: time.Second})
	if result.Err != nil {
		t.Fatalf("Poll() error = %v", result.Err)
	}
	if result.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, want 200", result.StatusCode)
	}
}

func TestRenderTable(t *testing.T) {
	results := []Result{
		{Name: "backup-primary", StatusCode: http.StatusOK, Latency: 12 * time.Millisecond},
		{Name: "wal-archive", StatusCode: http.StatusServiceUnavailable, Latency: 7 * time.Millisecond},
	}
	var output strings.Builder
	if err := RenderTable(&output, results); err != nil {
		t.Fatalf("RenderTable() error = %v", err)
	}
	text := output.String()
	for _, want := range []string{"backup-primary", "UP", "503", "DOWN", "Service Unavailable"} {
		if !strings.Contains(text, want) {
			t.Fatalf("output missing %q:\n%s", want, text)
		}
	}
}
