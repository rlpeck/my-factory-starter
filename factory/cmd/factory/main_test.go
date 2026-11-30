package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the child-process contract without launching a real agent. Each
// stand-in understands its harness's native instruction/configuration recipe.
func TestHarnessConfigurationIsolation(t *testing.T) {
	for _, harness := range []string{"pi", "claude", "codex"} {
		t.Run(harness, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "folder with spaces")
			dir := filepath.Join(root, "validator")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			write := func(path, data string, mode os.FileMode) {
				t.Helper()
				if err := os.WriteFile(path, []byte(data), mode); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(dir, "AGENTS.md"), "first-machine-instructions", 0o644)
			write(filepath.Join(dir, "CLAUDE.md"), "@AGENTS.md\n", 0o644)
			write(filepath.Join(dir, "auth.json"), "{}", 0o600)
			write(filepath.Join(dir, ".credentials.json"), "{}", 0o600)
			path := filepath.Join(root, harness)
			write(path, `#!/bin/sh
set -eu
kind=$(basename "$0")
case "$kind" in
  pi)
    config=$PI_CODING_AGENT_DIR
    test -z "${CLAUDE_CONFIG_DIR:-}${CODEX_HOME:-}"
    no_context=false
    instructions=
    previous=
    for arg in "$@"; do
      if [ "$arg" = --no-context-files ]; then no_context=true; fi
      if [ "$previous" = --append-system-prompt ]; then instructions=$arg; fi
      previous=$arg
    done
    test "$no_context" = true
    test "$instructions" = "$config/AGENTS.md"
    ;;
  claude)
    config=$CLAUDE_CONFIG_DIR
    test -z "${PI_CODING_AGENT_DIR:-}${CODEX_HOME:-}"
    case "$*" in *'--setting-sources user'*) ;; *) exit 1 ;; esac
    test "$(cat "$config/CLAUDE.md")" = '@AGENTS.md'
    ;;
  codex)
    config=$CODEX_HOME
    test -z "${PI_CODING_AGENT_DIR:-}${CLAUDE_CONFIG_DIR:-}"
    case "$*" in *'project_doc_max_bytes=0'*) ;; *) exit 1 ;; esac
    ;;
esac
test "$PWD" = "$FACTORY_TEST_WORK_DIR"
case "$*" in *'--model configured-model'*) ;; *) exit 1 ;; esac
printf '{"marker":"%s"}\n' "$(cat "$config/AGENTS.md")"
`, 0o755)
			config, _ := json.Marshal(machine{Harness: path, Model: "configured-model"})
			write(filepath.Join(dir, "machine.json"), string(config), 0o644)
			for _, key := range []string{"PI_CODING_AGENT_DIR", "CLAUDE_CONFIG_DIR", "CODEX_HOME"} {
				t.Setenv(key, filepath.Join(root, "unrelated-user-config"))
			}
			t.Setenv("FACTORY_TEST_WORK_DIR", root)
			m, err := loadMachine(root, "validator")
			if err != nil {
				t.Fatal(err)
			}
			for _, marker := range []string{"first-machine-instructions", "changed-without-factory-edit"} {
				write(filepath.Join(dir, "AGENTS.md"), marker, 0o644)
				payload, err := runMachine(m, root, "Runtime task inputs only")
				if err != nil {
					t.Fatal(err)
				}
				var result struct{ Marker string }
				if err := json.Unmarshal(payload, &result); err != nil || result.Marker != marker {
					t.Fatalf("machine did not use its changed instructions: %s (%v)", payload, err)
				}
			}
		})
	}
}

func TestConfiguredProviderKey(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "doer")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"AGENTS.md":    "fixture instructions",
		"machine.json": `{"api_key_env":"FACTORY_UNIT_PROVIDER_KEY"}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("FACTORY_UNIT_PROVIDER_KEY", "")
	if _, err := loadMachine(filepath.Dir(dir), "doer"); err == nil || !strings.Contains(err.Error(), "doer cannot sign in") {
		t.Fatalf("expected sign-in failure, got %v", err)
	}
	t.Setenv("FACTORY_UNIT_PROVIDER_KEY", "synthetic-test-key")
	m, err := loadMachine(filepath.Dir(dir), "doer")
	if err != nil || m.Harness != "pi" {
		t.Fatalf("expected default harness with configured provider key, got %v", err)
	}
}
