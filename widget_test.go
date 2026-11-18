package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWidgetDoesNotPresentStaleQuotaAsCurrent(t *testing.T) {
	for _, tc := range []struct {
		name   string
		stale  bool
		failed bool
		want   string
	}{
		{name: "fresh", want: "7d 71%"},
		{name: "expired", stale: true, want: "opencode updating"},
		{name: "failed with expired cache", stale: true, failed: true, want: "opencode error"},
		{name: "failed with fresh cache", failed: true, want: "opencode error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("TMUX_TMPDIR", dir)
			t.Setenv("OPENCODE_AUTH_PATH", filepath.Join(dir, "absent-auth.json"))
			if err := os.WriteFile(filepath.Join(dir, "tmux"), []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir)
			p, err := cachePaths("opencode")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p.cache, []byte(`{"weekly":{"used_percent":29}}`), 0o600); err != nil {
				t.Fatal(err)
			}
			if tc.stale {
				old := time.Now().Add(-2 * cacheTTL)
				if err := os.Chtimes(p.cache, old, old); err != nil {
					t.Fatal(err)
				}
			}
			// Hold the refresh lock so rendering tests cannot launch background processes.
			if err := os.WriteFile(p.lock, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if tc.failed {
				if err := os.WriteFile(p.errMark, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			original := os.Stdout
			defer func() { os.Stdout = original }()
			os.Stdout = writer
			runErr := run("[", "]")
			_ = writer.Close()
			os.Stdout = original
			out, err := io.ReadAll(reader)
			if runErr != nil || err != nil {
				t.Fatalf("run: %v; read output: %v", runErr, err)
			}
			if !strings.Contains(string(out), tc.want) || !strings.HasPrefix(string(out), "[") || !strings.HasSuffix(string(out), "]\n") {
				t.Fatalf("output = %q, want wrapped %q", out, tc.want)
			}
			if tc.stale || tc.failed {
				if strings.Contains(string(out), "%") {
					t.Fatalf("unreliable quota displayed: %q", out)
				}
			}
		})
	}
}
