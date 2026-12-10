package steps

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (s *scenario) machineDir(role string) string {
	return filepath.Join(s.target, ".assembly-lines", s.selectedLine(), "machines", role)
}

func (s *scenario) prepareMachines() error {
	if err := s.writeLine(defaultLine); err != nil {
		return err
	}
	for _, role := range []string{"planner", "doer", "validator"} {
		dir := s.machineDir(role)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		for _, name := range []string{"AGENTS.md", ".gitignore", "CLAUDE.md", "config.toml"} {
			data, err := os.ReadFile(filepath.Join("..", "..", "tetris", "tetris-005", ".assembly-lines", "careful", "machines", role, name))
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
				return err
			}
		}
		config, _ := json.Marshal(map[string]string{
			"harness": filepath.Join(s.root, "bin", "test-agent"),
			"model":   "fixture-model", "api_key_env": "ANTHROPIC_API_KEY", "provider": "anthropic",
		})
		if err := os.WriteFile(filepath.Join(dir, "machine.json"), config, 0o644); err != nil {
			return err
		}
		if err := s.ownLogin(role); err != nil {
			return err
		}
	}
	return nil
}

func (s *scenario) configure(role, field, value string) error {
	path := filepath.Join(s.machineDir(role), "machine.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var config map[string]string
	if err := json.Unmarshal(data, &config); err != nil {
		return err
	}
	config[field] = value
	data, err = json.Marshal(config)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (s *scenario) roleExecutable(role string) string {
	data, _ := os.ReadFile(filepath.Join(s.machineDir(role), "machine.json"))
	var config map[string]string
	_ = json.Unmarshal(data, &config)
	harness := config["harness"]
	if harness == "" {
		harness = "pi-rpc-acp"
	}
	if !filepath.IsAbs(harness) {
		harness = filepath.Join(s.root, "bin", harness)
	}
	return harness
}

func (s *scenario) instructions(role, text string) error {
	path := filepath.Join(s.machineDir(role), "AGENTS.md")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, []byte("\n"+text+"\n")...), 0o644)
}

func (s *scenario) setLens(lens string) error {
	s.lens = lens
	path := filepath.Join(s.machineDir("validator"), "AGENTS.md")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	before, rest, ok := strings.Cut(string(data), "Your lens is ")
	if !ok {
		return fmt.Errorf("validator fixture has no lens")
	}
	_, after, ok := strings.Cut(rest, "Report specific")
	if !ok {
		return fmt.Errorf("validator fixture has no reporting instructions")
	}
	return os.WriteFile(path, []byte(before+"Your lens is "+lens+". Report specific"+after), 0o644)
}

func (s *scenario) ownLogin(role string) error {
	// Synthetic credentials: a real home login is never used by default tests.
	return os.WriteFile(filepath.Join(s.machineDir(role), "auth.json"), []byte(`{"test_login":"`+role+`"}`), 0o600)
}

func (s *scenario) checkAuth(method string) error {
	if err := s.success(); err != nil {
		return err
	}
	dir, err := os.ReadFile(s.roleExecutable("doer") + ".doer.config-dir")
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(dir)) != s.machineDir("doer") {
		return fmt.Errorf("doer used another configuration directory")
	}
	data, err := os.ReadFile(s.roleExecutable("doer") + ".doer.auth-method")
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(data)) != method {
		return fmt.Errorf("expected doer auth method %s, got %s", method, data)
	}
	return nil
}

func (s *scenario) checkLoginIgnored() error {
	path := filepath.Join(s.machineDir("doer"), "auth.json")
	if _, err := s.git(s.root, "check-ignore", path); err != nil {
		return err
	}
	if _, err := s.git(s.root, "ls-files", "--error-unmatch", path); err == nil {
		return fmt.Errorf("doer login is tracked")
	}
	return nil
}
