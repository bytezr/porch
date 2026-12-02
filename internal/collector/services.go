package collector

import (
	"context"
	"net/http"
	"sync"
	"time"

	"porch/internal/config"
	"porch/internal/metrics"
)

func checkServices(ctx context.Context, services []config.Service) []metrics.Service {
	result := make([]metrics.Service, len(services))
	client := &http.Client{Timeout: 2 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	var wg sync.WaitGroup
	for i, service := range services {
		result[i] = metrics.Service{Service: service, Status: "unknown"}
		if service.CheckURL == "" {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := time.Now()
			now := start.UTC()
			result[i].CheckedAt = &now
			result[i].Status = "offline"
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, service.CheckURL, nil)
			if err != nil {
				return
			}
			req.Header.Set("User-Agent", "Porch/health-check")
			res, err := client.Do(req)
			if err != nil {
				return
			}
			res.Body.Close()
			if res.StatusCode >= 200 && res.StatusCode < 400 {
				result[i].Status = "online"
				latency := time.Since(start).Milliseconds()
				result[i].Latency = &latency
			}
		}()
	}
	wg.Wait()
	client.CloseIdleConnections()
	return result
}
