package steps

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const testFinding = "Extract core logic from terminal input."

func (s *scenario) checkMachineCalls(role string, want int) error {
	data, err := os.ReadFile(s.roleExecutable(role) + "." + role + ".calls")
	if os.IsNotExist(err) && want == 0 {
		return nil
	}
	if err != nil {
		return fmt.Errorf("no %s calls recorded: %w", role, err)
	}
	count := len(strings.Split(strings.TrimSpace(string(data)), "\n"))
	if strings.TrimSpace(string(data)) == "" {
		count = 0
	}
	if count != want {
		return fmt.Errorf("expected %d %s calls, got %d", want, role, count)
	}
	return nil
}

func (s *scenario) machinePrompt(role string) (string, error) {
	if err := s.success(); err != nil {
		return "", err
	}
	data, err := os.ReadFile(s.roleExecutable(role) + "." + role + ".args")
	if err != nil {
		return "", fmt.Errorf("no %s prompt recorded: %w", role, err)
	}
	return string(data), nil
}

func (s *scenario) promptContains(role, text string) error {
	prompt, err := s.machinePrompt(role)
	if err != nil {
		return err
	}
	if !strings.Contains(strings.ToLower(prompt), strings.ToLower(text)) {
		return fmt.Errorf("%s prompt is missing %q: %s", role, text, prompt)
	}
	return nil
}

// This transparent wrapper records real machine calls. The special scenario
// can replace just the first doer attempt with deliberately untestable code.
func (s *scenario) installRealHarness(inject bool) error {
	pi, err := exec.LookPath("pi")
	if err != nil {
		return err
	}
	dir := filepath.Join(s.root, "bin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "real-pi"), []byte(pi), 0o644); err != nil {
		return err
	}
	script, err := os.ReadFile("testdata/real-agent.sh")
	if err != nil {
		return err
	}
	s.harness = filepath.Join(dir, "real-agent")
	if err := os.WriteFile(s.harness, script, 0o755); err != nil {
		return err
	}
	// This path is reached only for explicitly selected @real-agent examples.
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	for _, role := range []string{"planner", "doer", "validator"} {
		if err := s.configure(role, "harness", s.harness); err != nil {
			return err
		}
		if err := s.configure(role, "model", ""); err != nil {
			return err
		}
		login, err := os.ReadFile(filepath.Join(home, ".pi", "agent", "auth.json"))
		if err == nil {
			if err := os.WriteFile(filepath.Join(s.machineDir(role), "auth.json"), login, 0o600); err != nil {
				return err
			}
		} else if os.IsNotExist(err) {
			if err := os.Remove(filepath.Join(s.machineDir(role), "auth.json")); err != nil && !os.IsNotExist(err) {
				return err
			}
		} else {
			return err
		}
	}
	if inject {
		return os.WriteFile(filepath.Join(dir, "inject-untestable"), []byte("first doer attempt\n"), 0o644)
	}
	return nil
}

func (s *scenario) untestableAttempt() error {
	if !s.realAgent {
		return fmt.Errorf("this scenario requires real machines")
	}
	if err := s.installRealHarness(true); err != nil {
		return err
	}
	if _, err := os.Stat(s.planPath()); os.IsNotExist(err) {
		if err := s.run(false, false); err != nil {
			return err
		}
		if err := s.success(); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	plan, err := os.ReadFile(s.planPath())
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(s.root, "bin", "plan.before"), plan, 0o644); err != nil {
		return err
	}
	if err := s.run(false, false); err != nil {
		return err
	}
	return s.success()
}

func (s *scenario) checkValidatorReadOnly() error {
	before, err := os.ReadFile(s.agentExecutable() + ".validator.before")
	if err != nil {
		return err
	}
	after, err := os.ReadFile(s.agentExecutable() + ".validator.after")
	if err != nil {
		return err
	}
	if string(before) != string(after) {
		return fmt.Errorf("validator changed the plan or product files")
	}
	return nil
}

func (s *scenario) reviewFindings(lens string) error {
	response := s.agentExecutable() + ".validator.response.1"
	if _, err := os.Stat(response); err != nil {
		return fmt.Errorf("no validator response was recorded: %w", err)
	}
	return s.review(fmt.Sprintf("Read the actual validator response at %s and its prompt at %s.validator.args.1. Its findings must address %s; a satisfied verdict with no findings is acceptable only if supported by inspection of that lens.", response, s.agentExecutable(), lens))
}
