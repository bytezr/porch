package collector

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"porch/internal/metrics"
)

func readContainers(ctx context.Context, socket string) ([]metrics.Container, string) {
	result := []metrics.Container{}
	transport := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://docker/v1.44/containers/json?all=true", nil)
	if err != nil {
		return result, "Docker 采集请求无法创建"
	}
	res, err := client.Do(req)
	if err != nil {
		return result, "Docker 未连接，请检查 socket 挂载与读取权限"
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return result, "Docker API 返回异常状态"
	}
	var containers []struct {
		ID                   string `json:"Id"`
		Names                []string
		Image, State, Status string
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&containers); err != nil {
		return result, "Docker 数据无法解析"
	}
	for _, c := range containers {
		name := c.ID[:min(12, len(c.ID))]
		if len(c.Names) > 0 {
			name = strings.TrimPrefix(c.Names[0], "/")
		}
		result = append(result, metrics.Container{ID: c.ID, Name: name, Image: c.Image, State: c.State, Status: c.Status})
	}
	return result, ""
}
