package config

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server    Server    `yaml:"server"`
	Site      Site      `yaml:"site"`
	Collector Collector `yaml:"collector"`
	Services  []Service `yaml:"services"`
	Storage   []Volume  `yaml:"storage"`
	SMART     SMART     `yaml:"smart"`
	Docker    Docker    `yaml:"docker"`
}

type Server struct {
	Listen string `yaml:"listen"`
}
type Site struct {
	Title    string `yaml:"title" json:"title"`
	Subtitle string `yaml:"subtitle" json:"subtitle"`
}
type Collector struct {
	Interval         time.Duration `yaml:"interval"`
	HistoryMinutes   int           `yaml:"history_minutes"`
	NetworkInterface string        `yaml:"network_interface"`
}
type Service struct {
	ID          string `yaml:"id" json:"id"`
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description" json:"description"`
	URL         string `yaml:"url" json:"url"`
	Icon        string `yaml:"icon" json:"icon"`
	Category    string `yaml:"category" json:"category"`
	Color       string `yaml:"color" json:"color"`
	CheckURL    string `yaml:"check_url" json:"-"`
}
type Volume struct {
	Name   string `yaml:"name"`
	Path   string `yaml:"path"`
	Device string `yaml:"device"`
	Kind   string `yaml:"kind"`
}
type SMART struct {
	Enabled       bool   `yaml:"enabled"`
	JSONDirectory string `yaml:"json_directory"`
}
type Docker struct {
	Enabled bool   `yaml:"enabled"`
	Socket  string `yaml:"socket"`
}

func Defaults() Config {
	return Config{
		Server:    Server{Listen: "127.0.0.1:7680"},
		Site:      Site{Title: "Porch", Subtitle: "数字生活，从这里开始。"},
		Collector: Collector{Interval: time.Second, HistoryMinutes: 15},
		Storage:   []Volume{{Name: "系统磁盘", Path: "/", Kind: "system"}},
		Docker:    Docker{Socket: "/var/run/docker.sock"},
	}
}

func Load(path string) (Config, error) {
	cfg := Defaults()
	f, err := os.Open(path)
	if err != nil {
		return cfg, fmt.Errorf("read configuration: %w", err)
	}
	defer f.Close()
	decoder := yaml.NewDecoder(io.LimitReader(f, 1<<20))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("decode configuration: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return cfg, errors.New("configuration must contain a single YAML document")
	}
	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	if _, _, err := net.SplitHostPort(c.Server.Listen); err != nil {
		return fmt.Errorf("invalid server.listen: %w", err)
	}
	if c.Collector.Interval < time.Second || c.Collector.Interval > 30*time.Second {
		return errors.New("collector.interval must be between 1s and 30s")
	}
	if c.Collector.HistoryMinutes < 1 || c.Collector.HistoryMinutes > 60 {
		return errors.New("collector.history_minutes must be between 1 and 60")
	}
	ids := map[string]bool{}
	if len(c.Services) > 64 {
		return errors.New("at most 64 services can be configured")
	}
	for _, s := range c.Services {
		if s.ID == "" || s.Name == "" || ids[s.ID] {
			return errors.New("services require a name and a unique, non-empty id")
		}
		ids[s.ID] = true
		if err := validateURL(s.URL, true); err != nil {
			return fmt.Errorf("service %s: %w", s.ID, err)
		}
		if s.CheckURL != "" {
			if err := validateURL(s.CheckURL, false); err != nil {
				return fmt.Errorf("service %s check_url: %w", s.ID, err)
			}
		}
	}
	for _, v := range c.Storage {
		if v.Name == "" || !filepath.IsAbs(v.Path) {
			return errors.New("storage requires a name and absolute path")
		}
	}
	if c.SMART.Enabled && !filepath.IsAbs(c.SMART.JSONDirectory) {
		return errors.New("smart.json_directory must be an absolute path when enabled")
	}
	if c.Docker.Enabled && !filepath.IsAbs(c.Docker.Socket) {
		return errors.New("docker.socket must be an absolute path when enabled")
	}
	return nil
}

func validateURL(raw string, allowSMB bool) error {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil {
		return errors.New("URL must be absolute and must not contain credentials")
	}
	if u.Scheme != "http" && u.Scheme != "https" && !(allowSMB && u.Scheme == "smb") {
		return errors.New("URL scheme must be http, https or smb")
	}
	if strings.ContainsAny(raw, "\r\n") {
		return errors.New("URL contains invalid characters")
	}
	return nil
}
