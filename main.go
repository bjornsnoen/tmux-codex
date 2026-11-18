// tmux-codex prints the remaining OpenAI Codex quota in a tmux status line.
// It reuses OpenCode's ChatGPT OAuth login and never stores its credentials.
package main

import (
	"flag"
	"fmt"
	"os"
)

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
	if !validProvider(selected) {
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
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(*prefix, *suffix); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
