package metrics

import (
	"sync"
	"time"

	"porch/internal/config"
)

type System struct {
	Hostname        string      `json:"hostname"`
	OS              string      `json:"os"`
	Platform        string      `json:"platform"`
	PlatformVersion string      `json:"platform_version"`
	KernelVersion   string      `json:"kernel_version"`
	Arch            string      `json:"arch"`
	CPUModel        string      `json:"cpu_model"`
	LogicalCores    int         `json:"logical_cores"`
	PhysicalCores   int         `json:"physical_cores"`
	BootTime        uint64      `json:"boot_time"`
	Version         string      `json:"version"`
	Site            config.Site `json:"site"`
	IntervalSeconds float64     `json:"interval_seconds"`
	HistoryMinutes  int         `json:"history_minutes"`
	SMARTEnabled    bool        `json:"smart_enabled"`
	DockerEnabled   bool        `json:"docker_enabled"`
}
type CPU struct {
	Available   bool      `json:"available"`
	Usage       float64   `json:"usage"`
	PerCore     []float64 `json:"per_core"`
	Temperature *float64  `json:"temperature"`
	Frequency   float64   `json:"frequency_mhz"`
}
type Memory struct {
	Available bool    `json:"available"`
	Total     uint64  `json:"total"`
	Used      uint64  `json:"used"`
	Free      uint64  `json:"free"`
	Cached    uint64  `json:"cached"`
	Usage     float64 `json:"usage"`
	SwapTotal uint64  `json:"swap_total"`
	SwapUsed  uint64  `json:"swap_used"`
}
type Volume struct {
	Name       string  `json:"name"`
	Path       string  `json:"path"`
	Device     string  `json:"device"`
	Kind       string  `json:"kind"`
	Filesystem string  `json:"filesystem"`
	Total      uint64  `json:"total"`
	Used       uint64  `json:"used"`
	Free       uint64  `json:"free"`
	Usage      float64 `json:"usage"`
	Error      string  `json:"error,omitempty"`
}
type Disk struct {
	Name           string    `json:"name"`
	Model          string    `json:"model"`
	Healthy        *bool     `json:"healthy"`
	Temperature    *float64  `json:"temperature"`
	PercentageUsed *float64  `json:"percentage_used"`
	PowerOnHours   *uint64   `json:"power_on_hours"`
	MediaErrors    *uint64   `json:"media_errors"`
	CollectedAt    time.Time `json:"collected_at"`
	Stale          bool      `json:"stale"`
	Error          string    `json:"error,omitempty"`
}
type Interface struct {
	Name    string `json:"name"`
	IP      string `json:"ip"`
	MAC     string `json:"mac"`
	Up      bool   `json:"up"`
	RxBytes uint64 `json:"rx_bytes"`
	TxBytes uint64 `json:"tx_bytes"`
}
type Network struct {
	Available  bool        `json:"available"`
	RxRate     float64     `json:"rx_rate"`
	TxRate     float64     `json:"tx_rate"`
	RxBytes    uint64      `json:"rx_bytes"`
	TxBytes    uint64      `json:"tx_bytes"`
	Interfaces []Interface `json:"interfaces"`
}
type Process struct {
	PID    int32   `json:"pid"`
	Name   string  `json:"name"`
	CPU    float64 `json:"cpu"`
	Memory uint64  `json:"memory"`
}
type Container struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Image  string `json:"image"`
	State  string `json:"state"`
	Status string `json:"status"`
}
type Service struct {
	config.Service
	Status    string     `json:"status"`
	Latency   *int64     `json:"latency_ms"`
	CheckedAt *time.Time `json:"checked_at"`
}
type Snapshot struct {
	Timestamp  time.Time   `json:"timestamp"`
	Uptime     uint64      `json:"uptime"`
	CPU        CPU         `json:"cpu"`
	Memory     Memory      `json:"memory"`
	Storage    []Volume    `json:"storage"`
	Disks      []Disk      `json:"disks"`
	Network    Network     `json:"network"`
	Processes  []Process   `json:"processes"`
	Containers []Container `json:"containers"`
	Services   []Service   `json:"services"`
	IORead     float64     `json:"io_read"`
	IOWrite    float64     `json:"io_write"`
	Warnings   []string    `json:"warnings"`
}
type Point struct {
	Timestamp time.Time `json:"timestamp"`
	CPU       float64   `json:"cpu"`
	Memory    float64   `json:"memory"`
	Rx        float64   `json:"rx"`
	Tx        float64   `json:"tx"`
	IORead    float64   `json:"io_read"`
	IOWrite   float64   `json:"io_write"`
}

// Store owns the cached snapshot, a fixed-size ring and nonblocking SSE subscriptions.
// Published snapshots are immutable after Publish returns.
type Store struct {
	mu          sync.RWMutex
	snapshot    Snapshot
	points      []Point
	next        int
	count       int
	subscribers map[chan Snapshot]struct{}
}

func NewStore(capacity int) *Store {
	if capacity < 1 {
		capacity = 1
	}
	return &Store{points: make([]Point, capacity), subscribers: make(map[chan Snapshot]struct{})}
}
func (s *Store) Publish(v Snapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshot = v
	s.points[s.next] = Point{v.Timestamp, v.CPU.Usage, v.Memory.Usage, v.Network.RxRate, v.Network.TxRate, v.IORead, v.IOWrite}
	s.next = (s.next + 1) % len(s.points)
	if s.count < len(s.points) {
		s.count++
	}
	for ch := range s.subscribers {
		select {
		case ch <- v:
		default:
		}
	}
}
func (s *Store) Latest() Snapshot { s.mu.RLock(); defer s.mu.RUnlock(); return s.snapshot }
func (s *Store) History(since time.Time) []Point {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Point, 0, s.count)
	for i := 0; i < s.count; i++ {
		p := s.points[(s.next-s.count+i+len(s.points))%len(s.points)]
		if !p.Timestamp.Before(since) {
			result = append(result, p)
		}
	}
	return result
}
func (s *Store) Subscribe() (<-chan Snapshot, func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := make(chan Snapshot, 1)
	s.subscribers[ch] = struct{}{}
	return ch, func() { s.mu.Lock(); defer s.mu.Unlock(); delete(s.subscribers, ch) }
}
