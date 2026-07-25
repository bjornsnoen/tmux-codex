package main

import (
	"encoding/json"
	"fmt"
	"os"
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
