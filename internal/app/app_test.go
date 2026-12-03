package app

import (
	"io"
	"path/filepath"
	"testing"
)

func TestRejectUnsafeEndpoints(t *testing.T) {
	for _, args := range [][]string{{"--headless", "--address", "0.0.0.0:9000"}, {"--headless", "--address", "8.8.8.8:9000"}, {"--headless", "--lab", "--address", "8.8.8.8:9000"}} {
		args = append(args, "--data", filepath.Join(t.TempDir(), "state"))
		if err := Run("Server", args, io.Discard); err == nil {
			t.Fatal("unsafe endpoint accepted")
		}
	}
}
func TestServerLifecycleAndCleanup(t *testing.T) {
	dir := t.TempDir()
	if err := Run("Server", []string{"--headless", "--data", dir, "--lifetime", "150ms"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	matches, err := filepath.Glob(filepath.Join(dir, "complex-synthetic-*"))
	if err != nil || len(matches) != 0 {
		t.Fatal("synthetic area leaked", matches, err)
	}
	if err := Run("Server", []string{"--headless", "--data", dir, "--ready", filepath.Join(dir, "missing", "ready.json"), "--lifetime", "1s"}, io.Discard); err == nil {
		t.Fatal("ready I/O error ignored")
	}
}
