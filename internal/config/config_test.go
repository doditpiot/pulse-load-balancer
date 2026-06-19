package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAppliesDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"backends":["http://localhost:9001"]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.Port != 8080 || cfg.AdminPort != 8081 || cfg.Strategy != "round_robin" {
		t.Fatalf("defaults were not applied correctly: %+v", cfg)
	}
	if cfg.HealthCheck.IntervalSeconds != 10 || cfg.HealthCheck.TimeoutSeconds != 2 || cfg.HealthCheck.Path != "/" {
		t.Fatalf("health defaults were not applied correctly: %+v", cfg.HealthCheck)
	}
}

func TestLoadRejectsEmptyBackends(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"port":8080,"admin_port":8081}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(path); err == nil {
		t.Fatal("expected an error when no backend is configured")
	}
}
