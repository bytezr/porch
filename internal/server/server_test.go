package server

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"porch/internal/metrics"
)

func fixture() (*metrics.Store, http.Handler) {
	store := metrics.NewStore(5)
	store.Publish(metrics.Snapshot{Timestamp: time.Now(), CPU: metrics.CPU{Available: true, Usage: 42}})
	return store, New(metrics.System{HistoryMinutes: 15, Version: "test"}, store, fstest.MapFS{"index.html": {Data: []byte("<h1>Porch</h1>")}})
}

func TestCachedAPIAndHistoryValidation(t *testing.T) {
	_, handler := fixture()
	for _, tc := range []struct {
		path   string
		status int
	}{{"/api/v1/cpu", 200}, {"/api/v1/metrics", 200}, {"/api/v1/system", 200}, {"/healthz", 200}, {"/api/v1/metrics/history?minutes=1", 200}, {"/api/v1/metrics/history?minutes=16", 400}, {"/api/v1/metrics/history?minutes=-1", 400}, {"/api/v1/metrics/history?minutes=abc", 400}, {"/api/v1/missing", 404}} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.status {
			t.Errorf("%s = %d, want %d", tc.path, w.Code, tc.status)
		}
		if !json.Valid(w.Body.Bytes()) {
			t.Errorf("%s not JSON: %s", tc.path, w.Body.String())
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s missing cache policy", tc.path)
		}
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/cpu", strings.NewReader(`{}`)))
	if w.Code < 400 {
		t.Fatal("API accepted mutation")
	}
}

func TestReadinessAndEmbeddedAssets(t *testing.T) {
	store := metrics.NewStore(5)
	handler := New(metrics.System{}, store, fstest.MapFS{"index.html": {Data: []byte("Porch")}})
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
	if w.Code != 503 {
		t.Fatal("empty collector must not be ready")
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 200 || w.Body.String() != "Porch" || w.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("embedded index or security headers failed")
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/missing.js", nil))
	if w.Code != 404 {
		t.Fatal("missing static asset must be a 404")
	}
}

func TestSSEInitialSnapshotAndLiveUpdate(t *testing.T) {
	store, handler := fixture()
	srv := httptest.NewServer(handler)
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/v1/metrics/stream", nil)
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.Header.Get("Content-Type") != "text/event-stream; charset=utf-8" {
		t.Fatal("incorrect stream content type")
	}
	scanner := bufio.NewScanner(res.Body)
	readEvent := func() metrics.Snapshot {
		t.Helper()
		var snapshot metrics.Snapshot
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data: ") {
				if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &snapshot); err != nil {
					t.Fatal(err)
				}
				return snapshot
			}
		}
		t.Fatalf("stream ended: %v", scanner.Err())
		return snapshot
	}
	if readEvent().CPU.Usage != 42 {
		t.Fatal("did not send cached initial snapshot")
	}
	store.Publish(metrics.Snapshot{Timestamp: time.Now(), CPU: metrics.CPU{Usage: 73}})
	if readEvent().CPU.Usage != 73 {
		t.Fatal("did not push new snapshot")
	}
}
