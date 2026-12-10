package config

import (
	"os"
	"testing"
)

func TestConfigDefault(t *testing.T) {
	_ = os.Unsetenv("HOST")
	_ = os.Unsetenv("PORT")

	cfg, err := LoadWithArgs([]string{})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if cfg.Host != "127.0.0.1" {
		t.Errorf("expected host 127.0.0.1, got %s", cfg.Host)
	}
	if cfg.Port != "8080" {
		t.Errorf("expected port 8080, got %s", cfg.Port)
	}
	if cfg.Address() != "127.0.0.1:8080" {
		t.Errorf("expected address 127.0.0.1:8080, got %s", cfg.Address())
	}
}

func TestConfigProhibitsGlobalBindingByDefault(t *testing.T) {
	_ = os.Setenv("HOST", "0.0.0.0")
	_ = os.Unsetenv("ALLOW_GLOBAL_BIND")
	defer os.Unsetenv("HOST")
	defer os.Unsetenv("ALLOW_GLOBAL_BIND")

	// Via env
	_, err := LoadWithArgs([]string{})
	if err == nil {
		t.Fatal("expected error when binding to 0.0.0.0 via env without opt-in, got nil")
	}

	// Via flag
	_, err = LoadWithArgs([]string{"-host", "0.0.0.0"})
	if err == nil {
		t.Fatal("expected error when binding to 0.0.0.0 via flag without opt-in, got nil")
	}
}

func TestConfigAllowsGlobalBindingViaFlag(t *testing.T) {
	_ = os.Unsetenv("HOST")
	_ = os.Unsetenv("ALLOW_GLOBAL_BIND")
	defer os.Unsetenv("HOST")
	defer os.Unsetenv("ALLOW_GLOBAL_BIND")

	cfg, err := LoadWithArgs([]string{"-host", "0.0.0.0", "-allow-global-bind"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Host != "0.0.0.0" {
		t.Errorf("expected host 0.0.0.0, got %s", cfg.Host)
	}
}

func TestConfigAllowsGlobalBindingViaEnv(t *testing.T) {
	_ = os.Setenv("HOST", "0.0.0.0")
	_ = os.Setenv("ALLOW_GLOBAL_BIND", "true")
	defer os.Unsetenv("HOST")
	defer os.Unsetenv("ALLOW_GLOBAL_BIND")

	cfg, err := LoadWithArgs([]string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Host != "0.0.0.0" {
		t.Errorf("expected host 0.0.0.0, got %s", cfg.Host)
	}
}

func TestConfigCustomFlags(t *testing.T) {
	cfg, err := LoadWithArgs([]string{"-host", "127.0.0.2", "-port", "9090"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Host != "127.0.0.2" {
		t.Errorf("expected 127.0.0.2, got %s", cfg.Host)
	}
	if cfg.Port != "9090" {
		t.Errorf("expected 9090, got %s", cfg.Port)
	}
}
