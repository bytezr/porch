package collector

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"porch/internal/metrics"
)

// SMART is read from host-generated JSON; the HTTP server never executes commands.
func readSMART(directory string) ([]metrics.Disk, string) {
	result := []metrics.Disk{}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return result, "SMART 数据目录无法读取"
	}
	warning := ""
	for _, entry := range entries {
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		v := metrics.Disk{Name: strings.TrimSuffix(entry.Name(), ".json"), CollectedAt: info.ModTime().UTC(), Stale: time.Since(info.ModTime()) > 15*time.Minute}
		if info.Size() > 1<<20 {
			v.Error = "SMART 文件超过大小限制"
			result = append(result, v)
			warning = "部分 SMART 文件无法解析"
			continue
		}
		data, err := os.ReadFile(filepath.Join(directory, entry.Name()))
		if err != nil {
			v.Error = "SMART 文件无法读取"
			result = append(result, v)
			warning = "部分 SMART 文件无法读取"
			continue
		}
		var raw struct {
			Model  string `json:"model_name"`
			Status *struct {
				Passed *bool `json:"passed"`
			} `json:"smart_status"`
			Temperature struct {
				Current *float64 `json:"current"`
			} `json:"temperature"`
			Power struct {
				Hours *uint64 `json:"hours"`
			} `json:"power_on_time"`
			NVMe struct {
				Temperature    *float64 `json:"temperature"`
				PercentageUsed *float64 `json:"percentage_used"`
				PowerOnHours   *uint64  `json:"power_on_hours"`
				MediaErrors    *uint64  `json:"media_errors"`
			} `json:"nvme_smart_health_information_log"`
		}
		if err := json.Unmarshal(data, &raw); err != nil {
			v.Error = "SMART JSON 格式无效"
			warning = "部分 SMART 文件无法解析"
		} else {
			v.Model, v.Temperature, v.PowerOnHours = raw.Model, raw.Temperature.Current, raw.Power.Hours
			if raw.Status != nil {
				v.Healthy = raw.Status.Passed
			}
			if raw.NVMe.Temperature != nil {
				v.Temperature = raw.NVMe.Temperature
			}
			if raw.NVMe.PowerOnHours != nil {
				v.PowerOnHours = raw.NVMe.PowerOnHours
			}
			v.PercentageUsed, v.MediaErrors = raw.NVMe.PercentageUsed, raw.NVMe.MediaErrors
		}
		result = append(result, v)
	}
	if len(result) == 0 {
		warning = "SMART 目录中尚无硬盘数据"
	}
	return result, warning
}
