package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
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
	var auth authFile
	if os.Getenv("OPENCODE_AUTH_PATH") != "" {
		path, err := opencodeAuthPath()
		if err != nil {
			return authFile{}, err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return authFile{}, err
		}
		if err := json.Unmarshal(body, &auth); err != nil {
			return authFile{}, errors.New("invalid legacy OpenCode auth file")
		}
	} else {
		// V2 migrates auth.json into SQLite and never writes refreshed tokens back.
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		body, err := exec.CommandContext(ctx, "opencode", "api", "get", "/api/credential").Output()
		if err != nil {
			return authFile{}, fmt.Errorf("OpenCode credential request failed: %w", err)
		}
		var response struct {
			Data []struct {
				IntegrationID string          `json:"integrationID"`
				Active        bool            `json:"active"`
				Value         oauthCredential `json:"value"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &response); err != nil {
			return authFile{}, errors.New("invalid OpenCode credential response")
		}
		for _, entry := range response.Data {
			if entry.IntegrationID == "openai" && entry.Active {
				if entry.Value.MethodID == "chatgpt-token-sharing" {
					return authFile{}, errors.New(`ChatGPT quota is unavailable with OpenCode's "Sign in with ChatGPT"; use a legacy Codex login in OpenCode or select the codex provider`)
				}
				auth.OpenAI = entry.Value
				auth.OpenAI.AccountID = entry.Value.Metadata.AccountID
				break
			}
		}
	}
	if auth.OpenAI.Type != "oauth" || auth.OpenAI.Access == "" {
		return authFile{}, errors.New("OpenCode is not logged into OpenAI with OAuth")
	}
	if auth.OpenAI.AccountID == "" {
		return authFile{}, errors.New("OpenCode OAuth credential is missing the ChatGPT account ID required for quota lookups")
	}
	if auth.OpenAI.Expires > 0 && auth.OpenAI.Expires <= time.Now().UnixMilli() {
		return authFile{}, errors.New("OpenCode OAuth access token has expired")
	}
	return auth, nil
}
