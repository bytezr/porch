package collector

import (
	"context"
	"fmt"
	"net"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
	gnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
	"github.com/shirou/gopsutil/v4/sensors"

	"porch/internal/config"
	"porch/internal/metrics"
)

type Collector struct {
	cfg             config.Config
	store           *metrics.Store
	system          metrics.System
	mu              sync.RWMutex
	slow            metrics.Snapshot
	previousCPU     []cpu.TimesStat
	previousNetwork map[string]gnet.IOCountersStat
	previousIO      map[string]disk.IOCountersStat
	previousTime    time.Time
	processes       map[int32]*process.Process
}

func New(ctx context.Context, cfg config.Config, store *metrics.Store, version string) *Collector {
	c := &Collector{cfg: cfg, store: store, previousNetwork: map[string]gnet.IOCountersStat{}, processes: map[int32]*process.Process{}}
	c.system = metrics.System{OS: runtime.GOOS, Arch: runtime.GOARCH, Version: version, Site: cfg.Site, IntervalSeconds: cfg.Collector.Interval.Seconds(), HistoryMinutes: cfg.Collector.HistoryMinutes, SMARTEnabled: cfg.SMART.Enabled, DockerEnabled: cfg.Docker.Enabled}
	if h, err := host.InfoWithContext(ctx); err == nil {
		c.system.Hostname, c.system.Platform, c.system.PlatformVersion = h.Hostname, h.Platform, h.PlatformVersion
		c.system.KernelVersion, c.system.BootTime = h.KernelVersion, h.BootTime
	} else {
		c.system.Hostname, _ = os.Hostname()
	}
	if info, err := cpu.InfoWithContext(ctx); err == nil && len(info) > 0 {
		c.system.CPUModel = info[0].ModelName
	}
	c.system.LogicalCores, _ = cpu.CountsWithContext(ctx, true)
	c.system.PhysicalCores, _ = cpu.CountsWithContext(ctx, false)
	c.previousCPU, _ = cpu.TimesWithContext(ctx, true)
	c.slow = metrics.Snapshot{Storage: []metrics.Volume{}, Disks: []metrics.Disk{}, Processes: []metrics.Process{}, Containers: []metrics.Container{}, Services: []metrics.Service{}, Warnings: []string{}}
	for _, s := range cfg.Services {
		c.slow.Services = append(c.slow.Services, metrics.Service{Service: s, Status: "unknown"})
	}
	return c
}

func (c *Collector) System() metrics.System { return c.system }

func (c *Collector) Run(ctx context.Context) {
	go c.runSlow(ctx)
	c.collect(ctx)
	ticker := time.NewTicker(c.cfg.Collector.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.collect(ctx)
		}
	}
}

func (c *Collector) collect(parent context.Context) {
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	c.mu.RLock()
	v := c.slow
	c.mu.RUnlock()
	v.Warnings = append([]string{}, v.Warnings...)
	v.Timestamp = time.Now().UTC()
	v.CPU.PerCore = []float64{}
	if times, err := cpu.TimesWithContext(ctx, true); err == nil {
		if len(times) == len(c.previousCPU) && len(times) > 0 {
			v.CPU.Available = true
			for i, current := range times {
				usage := cpuUsage(c.previousCPU[i], current)
				v.CPU.PerCore = append(v.CPU.PerCore, usage)
				v.CPU.Usage += usage
			}
			v.CPU.Usage /= float64(len(times))
		}
		c.previousCPU = times
	} else {
		v.Warnings = append(v.Warnings, "CPU 指标暂时无法读取")
	}
	if m, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		v.Memory = metrics.Memory{Available: true, Total: m.Total, Used: m.Used, Free: m.Available, Cached: m.Cached, Usage: m.UsedPercent}
		if swap, err := mem.SwapMemoryWithContext(ctx); err == nil {
			v.Memory.SwapTotal, v.Memory.SwapUsed = swap.Total, swap.Used
		}
	} else {
		v.Warnings = append(v.Warnings, "内存指标暂时无法读取")
	}
	v.Uptime, _ = host.UptimeWithContext(ctx)
	v.Network = c.collectNetwork(ctx, v.Timestamp)
	if !v.Network.Available {
		v.Warnings = append(v.Warnings, "网卡指标暂时无法读取，请检查网卡配置")
	}
	if counters, err := disk.IOCountersWithContext(ctx); err == nil {
		seconds := v.Timestamp.Sub(c.previousTime).Seconds()
		for name, curr := range counters {
			// Partitions, device-mapper and loop devices can double-count physical I/O.
			if strings.HasPrefix(name, "loop") || strings.HasPrefix(name, "dm-") || isPartition(name) {
				continue
			}
			if prev, ok := c.previousIO[name]; ok && seconds > 0 {
				v.IORead += counterRate(prev.ReadBytes, curr.ReadBytes, seconds)
				v.IOWrite += counterRate(prev.WriteBytes, curr.WriteBytes, seconds)
			}
		}
		c.previousIO = counters
	}
	c.previousTime = v.Timestamp
	c.store.Publish(v)
}

func cpuUsage(previous, current cpu.TimesStat) float64 {
	total := func(t cpu.TimesStat) float64 {
		return t.User + t.System + t.Nice + t.Idle + t.Iowait + t.Irq + t.Softirq + t.Steal
	}
	delta := total(current) - total(previous)
	if delta <= 0 {
		return 0
	}
	idle := current.Idle + current.Iowait - previous.Idle - previous.Iowait
	return min(100, max(0, (delta-idle)/delta*100))
}

func counterRate(previous, current uint64, seconds float64) float64 {
	if seconds <= 0 || current < previous {
		return 0
	}
	return float64(current-previous) / seconds
}

func isPartition(name string) bool {
	if strings.HasPrefix(name, "nvme") || strings.HasPrefix(name, "mmcblk") {
		return strings.Contains(name, "p")
	}
	if strings.HasPrefix(name, "sd") || strings.HasPrefix(name, "vd") || strings.HasPrefix(name, "xvd") {
		last := name[len(name)-1]
		return last >= '0' && last <= '9'
	}
	return false
}

func (c *Collector) collectNetwork(ctx context.Context, now time.Time) metrics.Network {
	result := metrics.Network{Interfaces: []metrics.Interface{}}
	interfaces, err := gnet.InterfacesWithContext(ctx)
	if err != nil {
		return result
	}
	counters, err := gnet.IOCountersWithContext(ctx, true)
	if err != nil {
		return result
	}
	byName := map[string]gnet.IOCountersStat{}
	for _, counter := range counters {
		byName[counter.Name] = counter
	}
	seconds := now.Sub(c.previousTime).Seconds()
	for _, iface := range interfaces {
		if c.cfg.Collector.NetworkInterface != "" {
			if iface.Name != c.cfg.Collector.NetworkInterface {
				continue
			}
		} else if virtualInterface(iface.Name) {
			continue
		}
		up, loopback := false, false
		for _, flag := range iface.Flags {
			up = up || flag == "up"
			loopback = loopback || flag == "loopback"
		}
		if loopback {
			continue
		}
		counter, ok := byName[iface.Name]
		if !ok {
			continue
		}
		ip := ""
		for _, addr := range iface.Addrs {
			parsed, _, err := net.ParseCIDR(addr.Addr)
			if err == nil && parsed.To4() != nil {
				ip = parsed.String()
				break
			}
		}
		result.Interfaces = append(result.Interfaces, metrics.Interface{Name: iface.Name, IP: ip, MAC: iface.HardwareAddr, Up: up, RxBytes: counter.BytesRecv, TxBytes: counter.BytesSent})
		result.Available = true
		if !up {
			continue
		}
		result.RxBytes += counter.BytesRecv
		result.TxBytes += counter.BytesSent
		if prev, ok := c.previousNetwork[iface.Name]; ok && !c.previousTime.IsZero() {
			result.RxRate += counterRate(prev.BytesRecv, counter.BytesRecv, seconds)
			result.TxRate += counterRate(prev.BytesSent, counter.BytesSent, seconds)
		}
	}
	sort.Slice(result.Interfaces, func(i, j int) bool {
		if result.Interfaces[i].Up != result.Interfaces[j].Up {
			return result.Interfaces[i].Up
		}
		return result.Interfaces[i].Name < result.Interfaces[j].Name
	})
	c.previousNetwork = byName
	return result
}

func virtualInterface(name string) bool {
	for _, prefix := range []string{"lo", "veth", "docker", "br-", "virbr", "utun", "awdl", "llw", "gif", "stf", "bridge"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func (c *Collector) runSlow(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	iteration := 0
	var storageWarning, dockerWarning, smartWarning string
	for {
		c.mu.RLock()
		v := c.slow
		c.mu.RUnlock()
		if ctx.Err() != nil {
			return
		}
		if iteration%6 == 0 {
			v.Storage, storageWarning = c.collectStorage(ctx)
			v.Services = checkServices(ctx, c.cfg.Services)
		}
		if iteration%2 == 0 && c.cfg.Docker.Enabled {
			v.Containers, dockerWarning = readContainers(ctx, c.cfg.Docker.Socket)
		}
		if iteration%60 == 0 && c.cfg.SMART.Enabled {
			v.Disks, smartWarning = readSMART(c.cfg.SMART.JSONDirectory)
		}
		v.CPU.Temperature = nil
		if temps, err := sensors.TemperaturesWithContext(ctx); err == nil {
			for _, sensor := range temps {
				key := strings.ToLower(sensor.SensorKey)
				if (strings.Contains(key, "coretemp") || strings.Contains(key, "k10temp") || strings.Contains(key, "cpu") || strings.Contains(key, "soc_thermal")) && sensor.Temperature > 0 && sensor.Temperature < 150 {
					value := sensor.Temperature
					if v.CPU.Temperature == nil || value > *v.CPU.Temperature {
						v.CPU.Temperature = &value
					}
				}
			}
		}
		v.Processes = c.collectProcesses(ctx)
		v.Warnings = []string{}
		for _, warning := range []string{storageWarning, dockerWarning, smartWarning} {
			if warning != "" {
				v.Warnings = append(v.Warnings, warning)
			}
		}
		c.mu.Lock()
		c.slow = v
		c.mu.Unlock()
		iteration++
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (c *Collector) collectStorage(ctx context.Context) ([]metrics.Volume, string) {
	result := []metrics.Volume{}
	warning := ""
	for _, volume := range c.cfg.Storage {
		v := metrics.Volume{Name: volume.Name, Path: volume.Path, Device: volume.Device, Kind: volume.Kind}
		if usage, err := disk.UsageWithContext(ctx, volume.Path); err == nil {
			v.Filesystem, v.Total, v.Used, v.Free, v.Usage = usage.Fstype, usage.Total, usage.Used, usage.Free, usage.UsedPercent
		} else {
			v.Error = "挂载路径无法读取"
			warning = "部分存储路径无法读取，请检查只读挂载"
		}
		result = append(result, v)
	}
	return result, warning
}

func (c *Collector) collectProcesses(ctx context.Context) []metrics.Process {
	result := []metrics.Process{}
	pids, err := process.PidsWithContext(ctx)
	if err != nil {
		return result
	}
	next := map[int32]*process.Process{}
	for _, pid := range pids {
		if ctx.Err() != nil {
			break
		}
		p := c.processes[pid]
		if p == nil {
			p, err = process.NewProcessWithContext(ctx, pid)
			if err != nil {
				continue
			}
		}
		next[pid] = p
		memory, err := p.MemoryInfoWithContext(ctx)
		if err != nil {
			continue
		}
		name, err := p.NameWithContext(ctx)
		if err != nil {
			continue
		}
		usage, _ := p.PercentWithContext(ctx, 0)
		if c.system.LogicalCores > 0 {
			usage /= float64(c.system.LogicalCores)
		}
		result = append(result, metrics.Process{PID: pid, Name: name, CPU: min(100, max(0, usage)), Memory: memory.RSS})
	}
	c.processes = next
	sort.Slice(result, func(i, j int) bool {
		if result[i].CPU != result[j].CPU {
			return result[i].CPU > result[j].CPU
		}
		return result[i].Memory > result[j].Memory
	})
	return result[:min(10, len(result))]
}

func (c *Collector) String() string { return fmt.Sprintf("%s (%s)", c.system.Hostname, c.system.OS) }
