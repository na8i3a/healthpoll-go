package main

import (
	"strings"
	"testing"
	"time"
)

func TestParseEndpoints(t *testing.T) {
	input := `# sqlite backup fleet
[backup-primary]
url = http://127.0.0.1:8081/health
timeout = 2s

[wal-archive]
url = https://127.0.0.1:8082/health
`
	got, err := ParseEndpoints(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseEndpoints() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
	if got[0].Name != "backup-primary" || got[0].Timeout != 2*time.Second {
		t.Fatalf("first endpoint = %+v", got[0])
	}
	if got[1].Timeout != defaultTimeout {
		t.Fatalf("default timeout = %s, want %s", got[1].Timeout, defaultTimeout)
	}
}

func TestParseEndpointsRejectsBadURL(t *testing.T) {
	input := "[backup-primary]\nurl = ftp://127.0.0.1/health\n"
	if _, err := ParseEndpoints(strings.NewReader(input)); err == nil {
		t.Fatal("expected error for non-http url")
	}
}
