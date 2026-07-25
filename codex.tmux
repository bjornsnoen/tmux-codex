#!/usr/bin/env bash
# tmux-codex: show remaining OpenAI Codex quota from OpenCode's login.

CURRENT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BINARY="$CURRENT_DIR/bin/codex-quota"
PLACEHOLDER='#{codex_quota}'
printf -v QUOTED_BINARY '%q' "$BINARY"
COMMAND="#($QUOTED_BINARY)"

if [ ! -x "$BINARY" ] || [ "$CURRENT_DIR/main.go" -nt "$BINARY" ]; then
  mkdir -p "$CURRENT_DIR/bin"
  if ! (cd "$CURRENT_DIR" && go build -o "$BINARY" .) >/dev/null 2>&1; then
    tmux display-message "tmux-codex: go build failed (is a Go toolchain installed?)"
    exit 0
  fi
fi

interpolate() {
  local option=$1
  local value
  value="$(tmux show-option -gqv "$option")"
  tmux set-option -gq "$option" "${value//$PLACEHOLDER/$COMMAND}"
}

interpolate status-right
interpolate status-left
