package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

func opencodeAuthPath() (string, error) {
	if path := os.Getenv("OPENCODE_AUTH_PATH"); path != "" {
		if filepath.IsAbs(path) {
			return path, nil
		}
		base, err := openCodeDataDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(base, path), nil
	}
	base, err := openCodeDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "opencode", "auth.json"), nil
}

func openCodeDataDir() (string, error) {
	if base := os.Getenv("XDG_DATA_HOME"); base != "" {
		return base, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share"), nil
}

func readAuth() (authFile, error) {
	path, err := opencodeAuthPath()
	if err != nil {
		return authFile{}, err
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return authFile{}, err
	}
	var auth authFile
	if err := json.Unmarshal(body, &auth); err != nil {
		return authFile{}, err
	}
	if auth.OpenAI.Type != "oauth" || auth.OpenAI.Access == "" || auth.OpenAI.AccountID == "" {
		return authFile{}, errors.New("OpenCode is not logged into OpenAI with OAuth")
	}
	if auth.OpenAI.Expires > 0 && auth.OpenAI.Expires <= time.Now().UnixMilli() {
		return authFile{}, errors.New("OpenCode OAuth access token has expired")
	}
	return auth, nil
}
