package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckStopped(t *testing.T) {
	processErr := errors.New("processing failed")
	tests := []struct {
		name        string
		cancel      bool
		err         error
		wantErrText string
		wantErr     error
	}{
		{name: "unexpected stop", wantErrText: "watcher stopped unexpectedly"},
		{name: "processing error", err: processErr, wantErr: processErr},
		{name: "canceled", cancel: true, err: context.Canceled},
		{name: "canceled after clean stop", cancel: true},
		{name: "processing error during cancellation", cancel: true, err: processErr, wantErr: processErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tt.cancel {
				cancel()
			}

			err := checkStopped(ctx, "watcher", tt.err)
			if tt.wantErrText != "" {
				if err == nil || err.Error() != tt.wantErrText {
					t.Fatalf("checkStopped() error = %v, want %q", err, tt.wantErrText)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("checkStopped() error = %v, want %v", err, tt.wantErr)
			}
		})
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
