# tmux-codex

Shows remaining OpenAI Codex quota in the tmux status line, for example
` 5h 73% ◑ · 7d 54% ◕ · C 123.45`. By default, it reuses a legacy Codex login
made inside OpenCode V2.

## Connect OpenAI in OpenCode

The default `opencode` provider requires **Codex browser (legacy)** or
**Codex device code (legacy)**. OpenCode's **Sign in with ChatGPT** option works
for model requests, but its token is rejected by the
[Codex usage endpoint](https://github.com/openai/codex/issues/54219).

In OpenCode, choose `/connect` → **OpenAI** → **Codex browser (legacy)**, or run:

```sh
opencode auth login openai --method chatgpt-browser
```

For **Codex device code (legacy)**, use `--method chatgpt-headless` instead.
Make the legacy login the active OpenAI credential if you have multiple logins.
The default provider uses that OpenCode login directly, without the Codex CLI
or an API key.

If the plugin is already installed, refresh immediately after switching logins:

```sh
~/.tmux/plugins/tmux-codex/bin/codex-quota --refresh
```

For a manual install, use the binary under your plugin directory instead.

## Installation

Install the Go toolchain first: `codex.tmux` builds the widget when the plugin loads.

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
# Quota source (default: OpenCode's active legacy Codex login).
set -g @codex_quota_provider 'opencode'
# To use a separate ChatGPT login in the Codex CLI instead:
# set -g @codex_quota_provider 'codex'

# Defaults require a Nerd Font.
set -g @codex_quota_icon 'C'
set -g @codex_quota_error_icon '!'
```

## Behaviour

- With `@codex_quota_provider 'opencode'`, the widget calls
  `https://chatgpt.com/backend-api/wham/usage` with the
  active OpenAI account's OAuth token and ChatGPT account ID obtained internally
  through `opencode api get /api/credential`. Credentials are never printed or
  cached. OpenCode V2 stores and refreshes credentials in its server database;
  its legacy `auth.json` is no longer updated after migration.
- An explicit `OPENCODE_AUTH_PATH` still selects a legacy auth file instead.
  Relative paths are resolved under `$XDG_DATA_HOME` (default: `~/.local/share`).
- The response is cached for five minutes under `$TMUX_TMPDIR/tmux-codex`, or
  `$XDG_CACHE_HOME/tmux-codex`, or `~/.cache/tmux-codex`.
- An expired cache shows `updating` while a detached process refreshes it,
  so tmux status rendering does not wait for a network request. Failed refreshes
  show an error instead of silently displaying old percentages.
- To diagnose a refresh failure, run `~/.tmux/plugins/tmux-codex/bin/codex-quota --refresh`.
  OpenCode owns token refresh; the widget does not rotate or write credentials.
- The cache contains only normalized quota data, never OAuth credentials.
- The five-hour and weekly limits are identified by their durations (300 and
  10,080 minutes). If OpenAI omits either window, the widget omits that field.
- Circle fill shows time remaining until reset, rounded up to the next quarter:
  `●` >75%, `◕` >50–75%, `◑` >25–50%, `◔` >0–25%, and `○` when reset is due.
  Percentages still show quota remaining, independently of the circles. Indicators
  count down from cached reset timestamps without extra requests and are omitted
  when the timestamp is unavailable.
- Credits are shown only when a finite positive balance is available. Unlimited
  credits are shown as `C inf`.
- When using an explicit legacy auth file, its modification time causes the
  quota cache to refresh early. V2 credentials are reread on each five-minute refresh.
- With `@codex_quota_provider 'codex'`, the widget asks `codex app-server` for
  `account/rateLimits/read`; the Codex CLI manages its own authentication.
