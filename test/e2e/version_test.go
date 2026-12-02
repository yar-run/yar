//go:build e2e

package e2e

import (
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	env, _ := isolatedEnv(t)
	got := run(t, env, "--version")
	if got.exitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", got.exitCode, got.stderr)
	}
	if !strings.HasPrefix(got.stdout, "yar version ") {
		t.Errorf("stdout = %q, want prefix %q", got.stdout, "yar version ")
	}
}

func TestUnknownCommandFails(t *testing.T) {
	env, _ := isolatedEnv(t)
	got := run(t, env, "no-such-command")
	if got.exitCode == 0 {
		t.Fatalf("exit code = 0, want non-zero for an unknown command")
	}
}
