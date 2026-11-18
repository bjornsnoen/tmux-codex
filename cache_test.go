package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFailedRefreshMarksErrorWithExistingCache(t *testing.T) {
	dir := t.TempDir()
	p := paths{cache: filepath.Join(dir, "quota.json"), lock: filepath.Join(dir, "lock"), errMark: filepath.Join(dir, "error")}
	body := []byte(`{"weekly":{"used_percent":2}}`)
	if err := os.WriteFile(p.cache, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := refresh(p, "invalid"); err == nil {
		t.Fatal("refresh should fail for an unknown provider")
	}
	if !exists(p.errMark) {
		t.Fatal("failed refresh must mark an error even when a cache exists")
	}
	got, err := os.ReadFile(p.cache)
	if err != nil || string(got) != string(body) {
		t.Fatalf("failed refresh changed cache: %q, %v", got, err)
	}
}

func TestV2CacheIgnoresLegacyAuthFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMUX_TMPDIR", dir)
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("OPENCODE_AUTH_PATH", "")
	p, err := cachePaths("opencode")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.cache, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Minute)
	if err := os.Chtimes(p.cache, old, old); err != nil {
		t.Fatal(err)
	}
	legacy, err := opencodeAuthPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(legacy), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !cacheFresh(p, "opencode") {
		t.Fatal("V2 cache freshness must not depend on the legacy auth file")
	}
	t.Setenv("OPENCODE_AUTH_PATH", legacy)
	if cacheFresh(p, "opencode") {
		t.Fatal("an explicitly selected auth file must still invalidate an older cache")
	}
}
