package main

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInvalidCLIConfig(t *testing.T) {
	if os.Getenv("YTC_TEST_CONFIG_CLI") == "1" {
		os.Args = append([]string{"ytc"}, flag.Args()...)
		flag.CommandLine = flag.NewFlagSet("ytc", flag.ExitOnError)
		os.Exit(run())
	}
	path := filepath.Join(t.TempDir(), "config.toml")
	check := func(want string, args ...string) {
		t.Helper()
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestInvalidCLIConfig$", "--", "--config", path}, args...)...)
		cmd.Env = append(os.Environ(), "YTC_TEST_CONFIG_CLI=1")
		out, err := cmd.CombinedOutput()
		if err == nil || cmd.ProcessState.ExitCode() != 1 || !strings.Contains(string(out), want) {
			t.Fatalf("%v: %s (%v)", args, out, err)
		}
	}
	check(path, "--doctor")
	if err := os.WriteFile(path, []byte("quality = ["), 0600); err != nil {
		t.Fatal(err)
	}
	check(path, "--doctor")
	if err := os.WriteFile(path, []byte("quality='oops'"), 0600); err != nil {
		t.Fatal(err)
	}
	check("invalid quality", "--doctor")
	check("invalid quality", "--check-config")
	if err := os.WriteFile(path, []byte("quality='720'"), 0600); err != nil {
		t.Fatal(err)
	}
	check("invalid quality", "-q", "oops", "--check-config")
}
