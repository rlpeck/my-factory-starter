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
	return s.recordedPrompts(role)
}

func (s *scenario) recordedPrompts(role string) (string, error) {
	path := s.roleExecutable(role) + "." + role
	data, err := os.ReadFile(path + ".calls")
	if err != nil {
		return "", fmt.Errorf("no %s calls recorded: %w", role, err)
	}
	var prompts []string
	for i := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		data, err := os.ReadFile(fmt.Sprintf("%s.args.%d", path, i+1))
		if err != nil {
			return "", err
		}
		prompts = append(prompts, string(data))
	}
	return strings.Join(prompts, "\n"), nil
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
	entries, err := os.ReadDir(filepath.Dir(s.machineDir("planner")))
	if err != nil {
		return err
	}
	providers := map[string]bool{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		role := entry.Name()
		model := ""
		if strings.HasPrefix(role, "reviewer_") {
			model = os.Getenv("FACTORY_REAL_" + strings.ToUpper(role) + "_MODEL")
			provider, _, ok := strings.Cut(model, "/")
			if !ok || provider == "" || providers[provider] {
				return fmt.Errorf("set FACTORY_REAL_REVIEWER_1_MODEL, FACTORY_REAL_REVIEWER_2_MODEL and FACTORY_REAL_REVIEWER_3_MODEL to provider/model names from three different providers")
			}
			providers[provider] = true
		}
		if err := s.configure(role, "harness", s.harness); err != nil {
			return err
		}
		if err := s.configure(role, "model", model); err != nil {
			return err
		}
		login, err := os.ReadFile(filepath.Join(home, ".pi", "agent", "auth.json"))
		if err == nil {
			if err := os.Remove(filepath.Join(s.machineDir(role), "auth.json")); err != nil && !os.IsNotExist(err) {
				return err
			}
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
