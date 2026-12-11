package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stubOpenCode(t *testing.T, response string, fail bool) {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\n[ \"$*\" = 'api get /api/credential' ] || exit 2\n"
	script += "printf '%s\\n' '" + strings.ReplaceAll(response, "'", "'\\''") + "'\n"
	if fail {
		script += "printf '%s\\n' 'synthetic-secret' >&2\nexit 1\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "opencode"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("OPENCODE_AUTH_PATH", "")
}

func TestReadV2AuthSelectsActiveOpenAIAccount(t *testing.T) {
	stubOpenCode(t, `{"data":[
		{"integrationID":"anthropic","active":true,"value":{"type":"key"}},
		{"integrationID":"openai","active":false,"value":{"type":"oauth","methodID":"chatgpt-token-sharing","access":"old"}},
		{"integrationID":"openai","active":true,"value":{"type":"oauth","access":"current","expires":4102444800000,"metadata":{"accountID":"active"}}}
	]}`, false)
	auth, err := readAuth()
	if err != nil {
		t.Fatal(err)
	}
	if auth.OpenAI.Access != "current" || auth.OpenAI.AccountID != "active" {
		t.Fatal("did not select the active V2 OpenAI OAuth account")
	}
}

func TestReadV2AuthExplainsUnsupportedChatGPTLogin(t *testing.T) {
	stubOpenCode(t, `{"data":[
		{"integrationID":"openai","active":true,"value":{"type":"oauth","methodID":"chatgpt-token-sharing","access":"test"}}
	]}`, false)
	_, err := readAuth()
	if err == nil || !strings.Contains(err.Error(), "legacy Codex login") {
		t.Fatal("expected a quota-specific error with a supported login option")
	}
}

func TestReadV2AuthRejectsInvalidCredentials(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response string
	}{
		{"no accounts", `{"data":[]}`},
		{"inactive", `{"data":[{"integrationID":"openai","active":false,"value":{"type":"oauth","access":"test","metadata":{"accountID":"test"}}}]}`},
		{"API key", `{"data":[{"integrationID":"openai","active":true,"value":{"type":"key","access":"test","metadata":{"accountID":"test"}}}]}`},
		{"missing account ID", `{"data":[{"integrationID":"openai","active":true,"value":{"type":"oauth","access":"test"}}]}`},
		{"missing token", `{"data":[{"integrationID":"openai","active":true,"value":{"type":"oauth","metadata":{"accountID":"test"}}}]}`},
		{"expired", `{"data":[{"integrationID":"openai","active":true,"value":{"type":"oauth","access":"test","expires":1,"metadata":{"accountID":"test"}}}]}`},
		{"malformed response", `synthetic-secret`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stubOpenCode(t, tc.response, false)
			_, err := readAuth()
			if err == nil {
				t.Fatal("expected invalid credentials to be rejected")
			}
			if strings.Contains(err.Error(), "synthetic-secret") {
				t.Fatal("credential response leaked into the error")
			}
		})
	}
}

func TestReadV2AuthDoesNotExposeFailedCommandOutput(t *testing.T) {
	stubOpenCode(t, "synthetic-secret", true)
	_, err := readAuth()
	if err == nil || strings.Contains(err.Error(), "synthetic-secret") {
		t.Fatal("failed credential command must return an error without exposing its output")
	}
}

func TestExplicitLegacyAuthPathStillWorks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy-auth.json")
	if err := os.WriteFile(path, []byte(`{"openai":{"type":"oauth","access":"test","accountId":"legacy"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OPENCODE_AUTH_PATH", path)
	t.Setenv("PATH", dir)
	auth, err := readAuth()
	if err != nil {
		t.Fatal(err)
	}
	if auth.OpenAI.AccountID != "legacy" {
		t.Fatal("explicit legacy auth path was ignored")
	}
}
