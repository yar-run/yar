//go:build e2e

package e2e

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigGetDefaults(t *testing.T) {
	env, home := isolatedEnv(t)
	got := run(t, env, "config", "get")
	if got.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", got.exitCode, got.stderr)
	}
	want := filepath.Join(home, "config", "yar", "config.yaml")
	if !strings.Contains(got.stdout, want) {
		t.Errorf("stdout does not name the isolated config path %q:\n%s", want, got.stdout)
	}
	if !strings.Contains(got.stdout, "network.name: yar-net") {
		t.Errorf("stdout lacks the default network name:\n%s", got.stdout)
	}
}

func TestConfigGetJSON(t *testing.T) {
	env, _ := isolatedEnv(t)
	got := run(t, env, "config", "get", "-o", "json")
	if got.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", got.exitCode, got.stderr)
	}
	var cfg map[string]any
	if err := json.Unmarshal([]byte(got.stdout), &cfg); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, got.stdout)
	}
	network, ok := cfg["network"].(map[string]any)
	if !ok || network["name"] != "yar-net" {
		t.Errorf("network = %v, want name yar-net", cfg["network"])
	}
}
