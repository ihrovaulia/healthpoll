package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseConfig(t *testing.T) {
	input := `[api]
url = https://api.internal/health
expect = 204

[web]
url = http://web.internal/ready
method = HEAD
`
	cfg, err := parseConfig(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Endpoints) != 2 {
		t.Fatalf("got %d endpoints", len(cfg.Endpoints))
	}
	if cfg.Endpoints[0].Method != "GET" || cfg.Endpoints[0].Expect != 204 {
		t.Fatalf("unexpected defaults: %+v", cfg.Endpoints[0])
	}
	if cfg.Endpoints[1].Method != "HEAD" {
		t.Fatalf("unexpected method: %s", cfg.Endpoints[1].Method)
	}
}

func TestParseConfigRejectsMissingURL(t *testing.T) {
	_, err := parseConfig(strings.NewReader("[x]\nexpect = 200\n"))
	if err == nil {
		t.Fatal("expected missing url error")
	}
}

func TestPollAndRender(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method: %s", r.Method)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	poller := NewPoller(time.Second)
	result := poller.Poll(context.Background(), Endpoint{
		Name:   "api",
		URL:    server.URL,
		Method: http.MethodGet,
		Expect: http.StatusNoContent,
	})
	if !result.OK || result.Status != http.StatusNoContent {
		t.Fatalf("unexpected result: %+v", result)
	}

	var output strings.Builder
	if err := RenderTable(&output, []Result{result}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "api") || !strings.Contains(output.String(), "ok") {
		t.Fatalf("missing row: %s", output.String())
	}
}

func TestLoadConfigFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "endpoints.ini")
	data := []byte("[api]\nurl = http://127.0.0.1/health\n")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Endpoints) != 1 || cfg.Endpoints[0].Expect != 200 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}
