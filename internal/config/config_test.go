package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadDefaultsAndStrictYAML(t *testing.T) {
	c, err := Load(writeConfig(t, "site:\n  title: My Porch\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Site.Title != "My Porch" || c.Collector.Interval != time.Second || c.Server.Listen != "127.0.0.1:7680" {
		t.Fatalf("defaults were lost: %+v", c)
	}
	for _, body := range []string{"site:\n  unknown: true", "collector:\n  interval: 100ms", "collector:\n  history_minutes: 0", "site: {}\n---\nsite: {}", "server:\n  listen: nonsense", "storage:\n  - name: data\n    path: ../data", "smart:\n  enabled: true\n  json_directory: relative"} {
		if _, err := Load(writeConfig(t, body)); err == nil {
			t.Errorf("accepted invalid YAML: %s", body)
		}
	}
}

func TestServiceValidation(t *testing.T) {
	for _, value := range []string{"javascript:alert(1)", "file:///etc/passwd", "https://user:password@nas.local", "/relative", "http://"} {
		c := Defaults()
		c.Services = []Service{{ID: "a", Name: "A", URL: value}}
		if c.Validate() == nil {
			t.Errorf("accepted unsafe service URL %q", value)
		}
	}
	c := Defaults()
	c.Services = []Service{{ID: "a", Name: "A", URL: "smb://nas.local/data"}}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	c.Services[0].CheckURL = "smb://nas.local"
	if c.Validate() == nil {
		t.Fatal("accepted SMB health check")
	}
	c.Services[0].CheckURL = ""
	c.Services = append(c.Services, c.Services[0])
	if c.Validate() == nil {
		t.Fatal("accepted duplicate ids")
	}
}

func TestRepositoryConfigurations(t *testing.T) {
	for _, name := range []string{"config.yaml", "config.docker.yaml"} {
		c, err := Load(filepath.Join("..", "..", name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(c.Services) != 6 || !strings.Contains(c.Site.Subtitle, "数字生活") {
			t.Fatalf("unexpected example config: %s", name)
		}
	}
}
