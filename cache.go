package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

const cacheTTL = 5 * time.Minute

type paths struct {
	cache   string
	lock    string
	errMark string
}

func cachePaths(provider string) (paths, error) {
	base := os.Getenv("TMUX_TMPDIR")
	if base == "" {
		base = os.Getenv("XDG_CACHE_HOME")
	}
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return paths{}, err
		}
		base = filepath.Join(home, ".cache")
	}
	dir := filepath.Join(base, "tmux-codex")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return paths{}, err
	}
	return paths{
		cache:   filepath.Join(dir, provider+"-quota.json"),
		lock:    filepath.Join(dir, provider+"-refresh.lock"),
		errMark: filepath.Join(dir, provider+"-error"),
	}, nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func cacheFresh(p paths, provider string) bool {
	info, err := os.Stat(p.cache)
	if err != nil || time.Since(info.ModTime()) >= cacheTTL {
		return false
	}
	if provider != "opencode" || os.Getenv("OPENCODE_AUTH_PATH") == "" {
		return true
	}
	authPath, err := opencodeAuthPath()
	if err != nil {
		return true
	}
	authInfo, err := os.Stat(authPath)
	return err != nil || !authInfo.ModTime().After(info.ModTime())
}

func startRefresh(p paths, provider string) {
	if info, err := os.Stat(p.lock); err == nil {
		if time.Since(info.ModTime()) < requestTimeout*2 {
			return
		}
		_ = os.Remove(p.lock)
	} else if !errors.Is(err, os.ErrNotExist) {
		return
	}
	lock, err := os.OpenFile(p.lock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return
	}
	_, _ = lock.WriteString(strconv.Itoa(os.Getpid()))
	_ = lock.Close()
	cmd := exec.Command(os.Args[0], "--refresh", "--provider", provider)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		_ = os.Remove(p.lock)
	}
}

func refresh(p paths, provider string) error {
	defer os.Remove(p.lock)
	value, err := fetch(provider)
	if err != nil {
		_ = os.WriteFile(p.errMark, nil, 0o644)
		return err
	}
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if err := os.WriteFile(p.cache, body, 0o600); err != nil {
		return err
	}
	_ = os.Remove(p.errMark)
	return nil
}
