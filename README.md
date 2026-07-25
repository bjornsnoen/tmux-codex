# tmux-codex

Shows the remaining OpenAI Codex quota from your existing OpenCode ChatGPT
login in the tmux status line, for example ` 5h 73% · 7d 54% · C 123.45`.

## Requirements

- OpenCode logged in to OpenAI through `opencode auth login`
- Go toolchain (`codex.tmux` builds a small native binary on install)

This plugin uses OpenCode's existing OAuth credentials. It does not require the
Codex CLI, an OpenAI API key, or a second OpenAI login by default.

## Installation

### With TPM

```tmux
set -g @plugin 'bjornsnoen/tmux-codex'
```

### Manual

```tmux
run-shell /path/to/tmux-codex/codex.tmux
```

## Usage

Add the placeholder to your status line:

```tmux
set -g status-right '#{codex_quota} | %H:%M'
```

### Themed status lines

Themes often replace `status-right`. Append the binary after the theme has run:

```tmux
run '~/.tmux/plugins/tpm/tpm'
set -ga status-right "#(~/.tmux/plugins/tmux-codex/bin/codex-quota --prefix '#[fg=#8be9fd,bg=#6272a4]#[fg=#282a36,bg=#8be9fd] ' --suffix ' ')"
```

`--prefix` and `--suffix` are printed only when the widget has content.

## Options

```tmux
# Authentication source (default: opencode).
set -g @codex_quota_provider 'opencode'
# set -g @codex_quota_provider 'codex'

# Defaults require a Nerd Font.
set -g @codex_quota_icon 'C'
set -g @codex_quota_error_icon '!'
```

## Behaviour

- With `@codex_quota_provider 'opencode'`, the widget calls
  `https://chatgpt.com/backend-api/wham/usage` with the
  OpenCode OAuth token and ChatGPT account ID in
  `$XDG_DATA_HOME/opencode/auth.json` (default:
  `~/.local/share/opencode/auth.json`). `OPENCODE_AUTH_PATH` is respected.
- The response is cached for five minutes under `$TMUX_TMPDIR/tmux-codex`, or
  `$XDG_CACHE_HOME/tmux-codex`, or `~/.cache/tmux-codex`.
- A stale cache is rendered immediately while a detached process refreshes it,
  so tmux status rendering does not wait for a network request.
- The cache contains only normalized quota data, never OAuth credentials.
- The five-hour and weekly limits are identified by their durations (300 and
  10,080 minutes). If OpenAI omits either window, the widget omits that field.
- Credits are shown only when a finite positive balance is available. Unlimited
  credits are shown as `C inf`.
- If OpenCode refreshes its OAuth login, the auth file modification time causes
  the quota cache to refresh early.
- With `@codex_quota_provider 'codex'`, the widget asks `codex app-server` for
  `account/rateLimits/read`; the Codex CLI manages its own authentication.
