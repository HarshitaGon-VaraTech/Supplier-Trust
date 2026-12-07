package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("ENGINE_PORT", "")
	t.Setenv("ENGINE_API_TOKEN", strings.Repeat("a", 64))
	cfg, err := Load()
	if err != nil || cfg.Port != 8081 {
		t.Fatalf("expected default port, got error %v", err)
	}
	t.Setenv("ENGINE_PORT", "invalid")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid port error")
	}
	t.Setenv("ENGINE_PORT", "8081")
	t.Setenv("ENGINE_API_TOKEN", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected missing token error")
	}
}
