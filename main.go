// tmux-codex prints the remaining OpenAI Codex quota in a tmux status line.
// It reuses OpenCode's ChatGPT OAuth login and never stores its credentials.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	cacheTTL         = 5 * time.Minute
	requestTimeout   = 10 * time.Second
	defaultIcon      = "\uf121" // nf-dev-code
	defaultErrorIcon = "\uf071" // nf-fa-exclamation_triangle
	usageURL         = "https://chatgpt.com/backend-api/wham/usage"
)

type authFile struct {
	OpenAI struct {
		Type      string `json:"type"`
		Access    string `json:"access"`
		Expires   int64  `json:"expires"`
		AccountID string `json:"accountId"`
	} `json:"openai"`
}

type usageResponse struct {
	PlanType  string `json:"plan_type"`
	RateLimit struct {
		Primary   *rateLimitWindow `json:"primary_window"`
		Secondary *rateLimitWindow `json:"secondary_window"`
	} `json:"rate_limit"`
	Credits *credits `json:"credits"`
}

type rateLimitWindow struct {
	UsedPercent        float64 `json:"used_percent"`
	LimitWindowSeconds int64   `json:"limit_window_seconds"`
	ResetAt            int64   `json:"reset_at"`
}

type credits struct {
	HasCredits bool   `json:"has_credits"`
	Unlimited  bool   `json:"unlimited"`
	Balance    string `json:"balance"`
}

// snapshot is credential-free, so it is safe to cache on disk.
type snapshot struct {
	FiveHour *window  `json:"five_hour,omitempty"`
	Weekly   *window  `json:"weekly,omitempty"`
	Credits  *credits `json:"credits,omitempty"`
	PlanType string   `json:"plan_type,omitempty"`
}

type window struct {
	UsedPercent float64 `json:"used_percent"`
	ResetsAt    int64   `json:"resets_at"`
}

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

func opencodeAuthPath() (string, error) {
	if path := os.Getenv("OPENCODE_AUTH_PATH"); path != "" {
		if filepath.IsAbs(path) {
			return path, nil
		}
		base := os.Getenv("XDG_DATA_HOME")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, ".local", "share")
		}
		return filepath.Join(base, path), nil
	}
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "opencode", "auth.json"), nil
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

type codexUsageResponse struct {
	RateLimits          *codexRateLimit            `json:"rateLimits"`
	RateLimitsByLimitID map[string]*codexRateLimit `json:"rateLimitsByLimitId"`
}

type codexRateLimit struct {
	Primary   *codexWindow `json:"primary"`
	Secondary *codexWindow `json:"secondary"`
	Credits   *credits     `json:"credits"`
	PlanType  string       `json:"planType"`
}

type codexWindow struct {
	UsedPercent        float64 `json:"usedPercent"`
	WindowDurationMins int64   `json:"windowDurationMins"`
	ResetsAt           int64   `json:"resetsAt"`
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

func normalizeCodex(limit *codexRateLimit) snapshot {
	result := snapshot{Credits: limit.Credits, PlanType: limit.PlanType}
	for _, candidate := range []*codexWindow{limit.Primary, limit.Secondary} {
		if candidate == nil {
			continue
		}
		item := &window{UsedPercent: candidate.UsedPercent, ResetsAt: candidate.ResetsAt}
		switch candidate.WindowDurationMins {
		case 300:
			result.FiveHour = item
		case 10080:
			result.Weekly = item
		}
	}
	return result
}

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

func normalize(usage usageResponse) snapshot {
	result := snapshot{Credits: usage.Credits, PlanType: usage.PlanType}
	for _, candidate := range []*rateLimitWindow{usage.RateLimit.Primary, usage.RateLimit.Secondary} {
		if candidate == nil {
			continue
		}
		item := &window{UsedPercent: candidate.UsedPercent, ResetsAt: candidate.ResetAt}
		switch candidate.LimitWindowSeconds {
		case 5 * 60 * 60:
			result.FiveHour = item
		case 7 * 24 * 60 * 60:
			result.Weekly = item
		}
	}
	return result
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
	if provider != "opencode" {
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
		if !exists(p.cache) {
			_ = os.WriteFile(p.errMark, nil, 0o644)
		}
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

func tmuxOption(name string) string {
	out, err := exec.Command("tmux", "show-option", "-gqv", name).Output()
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(out), "\n")
}

func selectedProvider() (string, error) {
	provider := tmuxOption("@codex_quota_provider")
	if provider == "" {
		provider = "opencode"
	}
	if provider != "opencode" && provider != "codex" {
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

func remaining(used float64) string {
	value := 100 - used
	if value < 0 {
		value = 0
	}
	if value > 100 {
		value = 100
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func format(value snapshot) string {
	parts := make([]string, 0, 3)
	if value.FiveHour != nil {
		parts = append(parts, "5h "+remaining(value.FiveHour.UsedPercent)+"%")
	}
	if value.Weekly != nil {
		parts = append(parts, "7d "+remaining(value.Weekly.UsedPercent)+"%")
	}
	if value.Credits != nil {
		if value.Credits.Unlimited {
			parts = append(parts, "C inf")
		} else if value.Credits.HasCredits && value.Credits.Balance != "" && value.Credits.Balance != "0" {
			parts = append(parts, "C "+value.Credits.Balance)
		}
	}
	return strings.Join(parts, " · ")
}

func run(prefix, suffix string) error {
	provider, err := selectedProvider()
	if err != nil {
		return err
	}
	p, err := cachePaths(provider)
	if err != nil {
		return err
	}
	if !cacheFresh(p, provider) {
		startRefresh(p, provider)
	}
	body, err := os.ReadFile(p.cache)
	if err == nil {
		var value snapshot
		if err := json.Unmarshal(body, &value); err != nil {
			return err
		}
		if text := format(value); text != "" {
			fmt.Printf("%s%s %s%s\n", prefix, icon("@codex_quota_icon", defaultIcon), text, suffix)
		}
		return nil
	}
	if exists(p.errMark) {
		fmt.Printf("%s%s %s error%s\n", prefix, icon("@codex_quota_error_icon", defaultErrorIcon), provider, suffix)
	}
	return nil
}

func main() {
	prefix := flag.String("prefix", "", "printed before the widget text (only when there is output)")
	suffix := flag.String("suffix", "", "printed after the widget text (only when there is output)")
	refreshOnly := flag.Bool("refresh", false, "refresh the cache in the background")
	provider := flag.String("provider", "", "quota provider: opencode or codex")
	flag.Parse()

	selected := *provider
	if selected == "" {
		var err error
		selected, err = selectedProvider()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if selected != "opencode" && selected != "codex" {
		fmt.Fprintln(os.Stderr, "invalid provider:", selected)
		os.Exit(1)
	}
	p, err := cachePaths(selected)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *refreshOnly {
		if err := refresh(p, selected); err != nil {
			os.Exit(1)
		}
		return
	}
	if err := run(*prefix, *suffix); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
