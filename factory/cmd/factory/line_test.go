package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunLineWithRenamedMachinesAndFields(t *testing.T) {
	root := t.TempDir()
	lineDir := filepath.Join(root, "line with spaces")
	target := filepath.Join(root, "output")
	write := func(path, text string, mode os.FileMode) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
	harness := filepath.Join(root, "machine-double")
	write(harness, `#!/bin/sh
set -eu
case "$(basename "$PI_CODING_AGENT_DIR")" in
  coordinator)
    case "$*" in *'"ready"'*) ;; *) exit 1 ;; esac
    mkdir -p .factory
    if git cat-file -e HEAD:generated.txt 2>/dev/null; then
      printf '%s\n' 'The work is finished.' > .factory/plan.md
      echo '{"ready":true}'
    else
      printf '%s\n' 'Make the product.' > .factory/plan.md
      echo '{"ready":false}'
    fi
    ;;
  builder)
    case "$*" in
      *'fix once'*) printf 'fixed\n' > generated.txt ;;
      *) printf 'first attempt\n' > generated.txt ;;
    esac
    echo '{}'
    ;;
  inspector)
    case "$*" in *'"approved"'*) ;; *) exit 1 ;; esac
    if grep -q '^fixed$' generated.txt; then
      echo '{"approved":true,"findings":[]}'
    else
      echo '{"approved":false,"findings":["fix once"]}'
    fi
    ;;
esac
`, 0o755)
	for _, name := range []string{"coordinator", "builder", "inspector"} {
		dir := filepath.Join(lineDir, "machines", name)
		write(filepath.Join(dir, "AGENTS.md"), "Fixture machine", 0o644)
		write(filepath.Join(dir, "auth.json"), "{}", 0o600)
		config, _ := json.Marshal(machine{Harness: harness})
		write(filepath.Join(dir, "machine.json"), string(config), 0o644)
	}
	write(filepath.Join(lineDir, "assembly-line.dot"), `digraph {
  start -> coordinator;
  coordinator -> builder [label="not ready"];
  coordinator -> finish [label="ready"];
  builder -> inspector;
  inspector -> builder [label="not approved"];
  inspector -> coordinator [label="approved"];
}`, 0o644)
	seed := filepath.Join(root, "seed.md")
	write(seed, "Build the fixture product", 0o644)
	for key, value := range map[string]string{
		"GIT_AUTHOR_NAME": "Factory tests", "GIT_AUTHOR_EMAIL": "factory@example.test",
		"GIT_COMMITTER_NAME": "Factory tests", "GIT_COMMITTER_EMAIL": "factory@example.test",
	} {
		t.Setenv(key, value)
	}
	if err := runFactory(lineDir, false, seed, target, 2); err != nil {
		t.Fatal(err)
	}
	product, err := gitOutput(target, "show", "HEAD:generated.txt")
	if err != nil || string(product) != "fixed\n" {
		t.Fatalf("findings were not applied and committed: %s (%v)", product, err)
	}
	commits, err := gitOutput(target, "log", "--format=%H", "--", "generated.txt")
	if err != nil || len(strings.Fields(string(commits))) != 1 {
		t.Fatalf("expected one work commit after validation: %s (%v)", commits, err)
	}
	status, err := gitOutput(target, "status", "--porcelain")
	if err != nil || len(status) != 0 {
		t.Fatalf("completed target is not clean: %s (%v)", status, err)
	}
}
