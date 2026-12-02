package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"porch/internal/metrics"
)

func New(system metrics.System, store *metrics.Store, assets fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if store.Latest().Timestamp.IsZero() {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "starting"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": system.Version})
	})
	mux.HandleFunc("GET /api/v1/system", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, http.StatusOK, system) })
	endpoints := map[string]func(metrics.Snapshot) any{
		"metrics":    func(v metrics.Snapshot) any { return v },
		"cpu":        func(v metrics.Snapshot) any { return v.CPU },
		"memory":     func(v metrics.Snapshot) any { return v.Memory },
		"storage":    func(v metrics.Snapshot) any { return v.Storage },
		"disks":      func(v metrics.Snapshot) any { return v.Disks },
		"network":    func(v metrics.Snapshot) any { return v.Network },
		"processes":  func(v metrics.Snapshot) any { return v.Processes },
		"containers": func(v metrics.Snapshot) any { return v.Containers },
		"services":   func(v metrics.Snapshot) any { return v.Services },
	}
	for path, selectValue := range endpoints {
		mux.HandleFunc("GET /api/v1/"+path, func(w http.ResponseWriter, r *http.Request) {
			v := store.Latest()
			if v.Timestamp.IsZero() {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "collector is starting"})
				return
			}
			writeJSON(w, http.StatusOK, selectValue(v))
		})
	}
	mux.HandleFunc("GET /api/v1/metrics/history", func(w http.ResponseWriter, r *http.Request) {
		minutes := system.HistoryMinutes
		if value := r.URL.Query().Get("minutes"); value != "" {
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > system.HistoryMinutes {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "minutes must be within the configured history window"})
				return
			}
			minutes = n
		}
		writeJSON(w, http.StatusOK, store.History(time.Now().Add(-time.Duration(minutes)*time.Minute)))
	})
	mux.HandleFunc("GET /api/v1/metrics/stream", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := w.(http.Flusher); !ok {
			http.Error(w, "streaming unavailable", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache, no-transform")
		w.Header().Set("X-Accel-Buffering", "no")
		controller := http.NewResponseController(w)
		ch, unsubscribe := store.Subscribe()
		defer unsubscribe()
		send := func(v metrics.Snapshot) error {
			if v.Timestamp.IsZero() {
				return nil
			}
			data, err := json.Marshal(v)
			if err != nil {
				return err
			}
			_ = controller.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if _, err := fmt.Fprintf(w, "event: metrics\nid: %d\ndata: %s\n\n", v.Timestamp.UnixMilli(), data); err != nil {
				return err
			}
			return controller.Flush()
		}
		if err := send(store.Latest()); err != nil {
			return
		}
		heartbeat := time.NewTicker(15 * time.Second)
		defer heartbeat.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case v := <-ch:
				if err := send(v); err != nil {
					return
				}
			case <-heartbeat.C:
				_ = controller.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if _, err := fmt.Fprint(w, ": heartbeat\n\n"); err != nil {
					return
				}
				if err := controller.Flush(); err != nil {
					return
				}
			}
		}
	})
	mux.HandleFunc("GET /api/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "endpoint not found"})
	})
	files := http.FileServer(http.FS(assets))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; font-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "read-only server"})
			return
		}
		defer func() {
			if err := recover(); err != nil {
				slog.Error("request panic", "error", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		mux.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Debug("response write interrupted", "error", err)
	}
}
