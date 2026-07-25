package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func tmuxOption(name string) string {
	out, err := exec.Command("tmux", "show-option", "-gqv", name).Output()
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(out), "\n")
}

func validProvider(provider string) bool {
	return provider == "opencode" || provider == "codex"
}

func selectedProvider() (string, error) {
	provider := tmuxOption("@codex_quota_provider")
	if provider == "" {
		provider = "opencode"
	}
	if !validProvider(provider) {
		return "", fmt.Errorf("invalid @codex_quota_provider %q (expected opencode or codex)", provider)
	}
	return provider, nil
}

func icon(option, fallback string) string {
	if value := tmuxOption(option); value != "" {
		return value
	}
	return fallback
}
