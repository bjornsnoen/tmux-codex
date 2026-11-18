package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

const (
	defaultIcon      = "\uf121" // nf-dev-code
	defaultErrorIcon = "\uf071" // nf-fa-exclamation_triangle
)

func run(prefix, suffix string) error {
	provider, err := selectedProvider()
	if err != nil {
		return err
	}
	p, err := cachePaths(provider)
	if err != nil {
		return err
	}
	fresh := cacheFresh(p, provider)
	if !fresh {
		startRefresh(p, provider)
	}
	if exists(p.errMark) {
		fmt.Printf("%s%s %s error%s\n", prefix, icon("@codex_quota_error_icon", defaultErrorIcon), provider, suffix)
		return nil
	}
	if !fresh {
		fmt.Printf("%s%s %s updating%s\n", prefix, icon("@codex_quota_icon", defaultIcon), provider, suffix)
		return nil
	}
	body, err := os.ReadFile(p.cache)
	if err == nil {
		var value snapshot
		if err := json.Unmarshal(body, &value); err != nil {
			return err
		}
		if text := format(value, time.Now()); text != "" {
			fmt.Printf("%s%s %s%s\n", prefix, icon("@codex_quota_icon", defaultIcon), text, suffix)
		}
		return nil
	}
	return nil
}
