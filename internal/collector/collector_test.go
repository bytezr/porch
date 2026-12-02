package collector

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"porch/internal/config"
)

func TestCPUCounterMath(t *testing.T) {
	previous := cpu.TimesStat{User: 100, Idle: 100, Iowait: 10, Guest: 5}
	current := cpu.TimesStat{User: 120, Idle: 150, Iowait: 40, Guest: 15}
	if got := cpuUsage(previous, current); got != 20 {
		t.Fatalf("usage = %v, want 20 (iowait is idle and guest already included)", got)
	}
	if cpuUsage(current, previous) != 0 {
		t.Fatal("counter reset produced negative CPU usage")
	}
	if cpuUsage(current, current) != 0 {
		t.Fatal("zero interval produced non-zero CPU usage")
	}
}

func TestCounterRatesAndPartitions(t *testing.T) {
	if counterRate(100, 200, 2) != 50 || counterRate(200, 100, 1) != 0 || counterRate(100, 200, 0) != 0 {
		t.Fatal("invalid counter rate")
	}
	for _, name := range []string{"sda1", "vda2", "nvme0n1p1", "mmcblk0p2"} {
		if !isPartition(name) {
			t.Errorf("%s is a partition", name)
		}
	}
	for _, name := range []string{"sda", "nvme0n1", "mmcblk0"} {
		if isPartition(name) {
			t.Errorf("%s is a whole disk", name)
		}
	}
}

func TestServicesReportRealStatusWithoutFollowingRedirects(t *testing.T) {
	redirected := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.WriteHeader(204)
		case "/redirect":
			w.Header().Set("Location", "/target")
			w.WriteHeader(302)
		case "/target":
			redirected = true
		default:
			w.WriteHeader(503)
		}
	}))
	defer srv.Close()
	result := checkServices(context.Background(), []config.Service{{ID: "ok", CheckURL: srv.URL + "/ok"}, {ID: "bad", CheckURL: srv.URL + "/bad"}, {ID: "unknown"}, {ID: "redirect", CheckURL: srv.URL + "/redirect"}})
	for i, status := range []string{"online", "offline", "unknown", "online"} {
		if result[i].Status != status {
			t.Errorf("service %d = %s, want %s", i, result[i].Status, status)
		}
	}
	if result[0].Latency == nil || result[2].CheckedAt != nil || redirected {
		t.Fatal("incorrect health check metadata or followed redirect")
	}
}

func TestSMARTMissingFieldsAndStaleFiles(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "nvme0.json")
	if err := os.WriteFile(file, []byte(`{"model_name":"NAS SSD","smart_status":{"passed":false},"nvme_smart_health_information_log":{"temperature":42,"percentage_used":8,"media_errors":2}}`), 0600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-20 * time.Minute)
	if err := os.Chtimes(file, old, old); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "empty.json"), []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bad.json"), []byte(`invalid`), 0600); err != nil {
		t.Fatal(err)
	}
	disks, warning := readSMART(dir)
	if warning == "" || len(disks) != 3 {
		t.Fatalf("disks=%v warning=%q", disks, warning)
	}
	for _, d := range disks {
		switch d.Name {
		case "nvme0":
			if !d.Stale || d.Healthy == nil || *d.Healthy || d.Temperature == nil || *d.Temperature != 42 || d.PowerOnHours != nil {
				t.Fatalf("incorrect NVMe decoding: %+v", d)
			}
		case "empty":
			if d.Healthy != nil || d.Temperature != nil || d.PercentageUsed != nil {
				t.Fatal("missing SMART fields must remain unknown")
			}
		case "bad":
			if d.Error == "" {
				t.Fatal("malformed SMART file not reported")
			}
		}
	}
}
