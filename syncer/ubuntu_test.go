package syncer

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCanceledContextDoesNotSkipCommand(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "usermod"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := (UbuntuSyncer{}).SetShell(ctx, "user1", "/bin/sh"); err != nil {
		t.Fatalf("SetShell() with canceled context: %v", err)
	}
}
