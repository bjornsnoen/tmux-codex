package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"time"
)

const (
	requestTimeout = 10 * time.Second
	usageURL       = "https://chatgpt.com/backend-api/wham/usage"
)

func fetch(provider string) (snapshot, error) {
	switch provider {
	case "opencode":
		return fetchOpenCode()
	case "codex":
		return fetchCodex()
	default:
		return snapshot{}, fmt.Errorf("unknown quota provider %q", provider)
	}
}

func fetchOpenCode() (snapshot, error) {
	auth, err := readAuth()
	if err != nil {
		return snapshot{}, err
	}

	request, err := http.NewRequest(http.MethodGet, usageURL, nil)
	if err != nil {
		return snapshot{}, err
	}
	request.Header.Set("Authorization", "Bearer "+auth.OpenAI.Access)
	request.Header.Set("ChatGPT-Account-Id", auth.OpenAI.AccountID)
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "tmux-codex")

	client := &http.Client{Timeout: requestTimeout}
	response, err := client.Do(request)
	if err != nil {
		return snapshot{}, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return snapshot{}, fmt.Errorf("OpenAI usage request failed: %s", response.Status)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return snapshot{}, err
	}
	var usage usageResponse
	if err := json.Unmarshal(body, &usage); err != nil {
		return snapshot{}, err
	}
	return normalize(usage), nil
}

func fetchCodex() (snapshot, error) {
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "codex", "app-server")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return snapshot{}, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return snapshot{}, err
	}
	if err := cmd.Start(); err != nil {
		return snapshot{}, err
	}
	defer func() {
		_ = stdin.Close()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}()

	encoder := json.NewEncoder(stdin)
	if err := encoder.Encode(map[string]any{
		"id":     1,
		"method": "initialize",
		"params": map[string]any{
			"clientInfo":   map[string]string{"name": "tmux-codex", "version": "1.0"},
			"capabilities": map[string]any{},
		},
	}); err != nil {
		return snapshot{}, err
	}

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		var message struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &message); err != nil || message.ID != 1 {
			continue
		}
		if len(message.Error) > 0 {
			return snapshot{}, fmt.Errorf("codex app-server initialization failed: %s", message.Error)
		}
		if err := encoder.Encode(map[string]any{"method": "initialized"}); err != nil {
			return snapshot{}, err
		}
		if err := encoder.Encode(map[string]any{"id": 2, "method": "account/rateLimits/read", "params": nil}); err != nil {
			return snapshot{}, err
		}
		break
	}
	if err := scanner.Err(); err != nil {
		return snapshot{}, err
	}
	for scanner.Scan() {
		var message struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &message); err != nil || message.ID != 2 {
			continue
		}
		if len(message.Error) > 0 {
			return snapshot{}, fmt.Errorf("codex app-server usage request failed: %s", message.Error)
		}
		var usage codexUsageResponse
		if err := json.Unmarshal(message.Result, &usage); err != nil {
			return snapshot{}, err
		}
		limit := usage.RateLimits
		if usage.RateLimitsByLimitID != nil && usage.RateLimitsByLimitID["codex"] != nil {
			limit = usage.RateLimitsByLimitID["codex"]
		}
		if limit == nil {
			return snapshot{}, errors.New("codex app-server returned no Codex rate limits")
		}
		return normalizeCodex(limit), nil
	}
	if err := scanner.Err(); err != nil {
		return snapshot{}, err
	}
	return snapshot{}, errors.New("codex app-server closed before returning rate limits")
}
