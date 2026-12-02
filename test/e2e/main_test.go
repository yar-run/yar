//go:build e2e

// Package e2e exercises the built yar binary as a black box. The binary under
// test is named by YAR_BIN; scripts/e2e-tests.sh builds it and sets it.
package e2e

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

var yarBin string

func TestMain(m *testing.M) {
	flag.Parse()
	if list := flag.Lookup("test.list"); list != nil && list.Value.String() != "" {
		os.Exit(m.Run()) // enumeration only: no binary is executed
	}
	yarBin = os.Getenv("YAR_BIN")
	if yarBin == "" {
		fmt.Fprintln(os.Stderr, "e2e: YAR_BIN is not set; run the suite through scripts/e2e-tests.sh")
		os.Exit(1)
	}
	if _, err := os.Stat(yarBin); err != nil {
		fmt.Fprintf(os.Stderr, "e2e: YAR_BIN %s: %v\n", yarBin, err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// result is the observable outcome of one yar invocation.
type result struct {
	stdout   string
	stderr   string
	exitCode int
}

// isolatedEnv returns an environment whose HOME and XDG directories live under
// a per-test temporary directory, so no test reads or writes the operator's files.
func isolatedEnv(t *testing.T) (env []string, home string) {
	t.Helper()
	home = t.TempDir()
	env = append(os.Environ(),
		"HOME="+home,
		"XDG_CONFIG_HOME="+filepath.Join(home, "config"),
		"XDG_CACHE_HOME="+filepath.Join(home, "cache"),
		"XDG_DATA_HOME="+filepath.Join(home, "data"),
	)
	return env, home
}

// run executes the binary under test with args in env.
func run(t *testing.T, env []string, args ...string) result {
	t.Helper()
	cmd := exec.Command(yarBin, args...)
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		code = exitErr.ExitCode()
	} else if err != nil {
		t.Fatalf("yar %v: %v", args, err)
	}
	return result{stdout: stdout.String(), stderr: stderr.String(), exitCode: code}
}
