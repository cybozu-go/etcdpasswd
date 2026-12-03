package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckStopped(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := checkStopped(ctx, "watcher", nil); err == nil {
		t.Fatal("expected error on unexpected stop")
	}

	cancel()

	if err := checkStopped(ctx, "watcher", context.Canceled); err != nil {
		t.Fatal(err)
	}

	want := errors.New("processing failed")
	if err := checkStopped(ctx, "watcher", want); !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

func TestLoadConfig(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		data     string
		wantKeep bool
	}{
		{
			name: "default",
			data: "endpoints:\n  - http://127.0.0.1:2379\n",
		},
		{
			name:     "keep supplementary groups",
			data:     "endpoints:\n  - http://127.0.0.1:2379\nkeep-supplementary-groups: true\n",
			wantKeep: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			p := filepath.Join(t.TempDir(), "config.yml")
			if err := os.WriteFile(p, []byte(tc.data), 0o644); err != nil {
				t.Fatal(err)
			}

			cfg, err := loadConfig(p)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.KeepSupplementaryGroups != tc.wantKeep {
				t.Errorf("KeepSupplementaryGroups = %v, want %v", cfg.KeepSupplementaryGroups, tc.wantKeep)
			}
			if len(cfg.Endpoints) != 1 || cfg.Endpoints[0] != "http://127.0.0.1:2379" {
				t.Errorf("Endpoints = %v", cfg.Endpoints)
			}
			if cfg.Prefix != "/passwd/" {
				t.Errorf("Prefix = %q, want the default", cfg.Prefix)
			}
		})
	}
}
