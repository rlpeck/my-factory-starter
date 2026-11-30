package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

func main() {
	lineDir := flag.String("line", "factory/assembly-lines/careful", "assembly line folder")
	checkLine := flag.Bool("check-line", false, "validate the assembly line without running machines")
	seed := flag.String("seed", "", "seed file")
	target := flag.String("target", "", "target folder")
	maxAttempts := flag.Int("max-attempts", 3, "maximum attempts per task")
	flag.Parse()
	if err := runFactory(*lineDir, *checkLine, *seed, *target, *maxAttempts); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runFactory(lineDir string, checkOnly bool, seed, target string, maxAttempts int) error {
	if !checkOnly && (seed == "" || target == "") {
		return fmt.Errorf("--seed and --target are required")
	}
	if !checkOnly {
		var err error
		seed, err = filepath.Abs(seed)
		if err != nil {
			return err
		}
		if _, err := os.Stat(seed); err != nil {
			return fmt.Errorf("there is no seed: %w", err)
		}
	}
	line, err := readLine(lineDir)
	if err != nil {
		return err
	}
	if checkOnly {
		fmt.Println("assembly line accepted")
		return nil
	}
	machines := map[string]machine{}
	for _, name := range line.nodes {
		if name == "start" || name == "finish" {
			continue
		}
		m, err := loadMachine(filepath.Join(lineDir, "machines"), name)
		if err != nil {
			return err
		}
		machines[name] = m
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	check := exec.Command("git", "-C", target, "rev-parse", "--show-toplevel")
	if err := check.Run(); err != nil {
		if _, err := gitOutput(target, "init"); err != nil {
			return err
		}
	}
	current, err := line.next("start", nil)
	if err != nil {
		return err
	}
	visits := map[string]int{}
	var findings []string
	for current != "finish" {
		if current == line.planner {
			if len(visits) != 0 {
				if err := commitChanges(target, ".", "Factory task"); err != nil {
					return err
				}
			}
			clear(visits)
			findings = nil
		} else {
			if visits[current] >= maxAttempts {
				return fmt.Errorf("task hit its attempt limit (%d): %v", maxAttempts, findings)
			}
			visits[current]++
		}
		if _, err := gitOutput(target, "add", "--", "."); err != nil {
			return err
		}
		work, err := gitOutput(target, "diff", "--cached", "--", ".")
		if err != nil {
			return err
		}
		fields, _ := json.Marshal(line.fields(current))
		feedback, _ := json.Marshal(findings)
		prompt := fmt.Sprintf(
			"Seed: %s\nPlan: .factory/plan.md\nCurrent task's work:\n%s\n"+
				"Validator findings: %s\n"+
				"Result: a single-line JSON object with these boolean fields: %s, "+
				"and findings (an array of strings, if any).",
			seed, work, feedback, fields,
		)
		payload, err := runMachine(machines[current], target, prompt)
		if err != nil {
			return fmt.Errorf("could not run %s or read its result: %w", current, err)
		}
		var result map[string]json.RawMessage
		if err := json.Unmarshal(payload, &result); err != nil || result == nil {
			return fmt.Errorf("could not read %s's result: expected a JSON object", current)
		}
		next, err := line.next(current, result)
		if err != nil {
			return err
		}
		if value, ok := result["findings"]; ok {
			if err := json.Unmarshal(value, &findings); err != nil {
				return fmt.Errorf("could not read %s's findings: %w", current, err)
			}
		}
		if current == line.planner {
			if err := commitChanges(target, ".factory/plan.md", "Record plan"); err != nil {
				return err
			}
		}
		current = next
	}
	fmt.Println("factory stopped")
	return nil
}

func gitOutput(target string, args ...string) ([]byte, error) {
	output, err := exec.Command("git", append([]string{"-C", target}, args...)...).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git %v: %w: %s", args, err, output)
	}
	return output, nil
}

func commitChanges(target, path, message string) error {
	changes, err := gitOutput(target, "status", "--porcelain", "--", path)
	if err != nil || len(changes) == 0 {
		return err
	}
	if _, err := gitOutput(target, "add", "--", path); err != nil {
		return err
	}
	output, err := gitOutput(target, "commit", "--only", "-m", message, "--", path)
	fmt.Print(string(output))
	return err
}

type machine struct {
	Harness   string `json:"harness"`
	Model     string `json:"model"`
	APIKeyEnv string `json:"api_key_env"`
	dir       string
}

func loadMachine(root, name string) (machine, error) {
	dir, err := filepath.Abs(filepath.Join(root, name))
	if err != nil {
		return machine{}, err
	}
	m := machine{Harness: "pi", dir: dir}
	data, err := os.ReadFile(filepath.Join(dir, "machine.json"))
	if err != nil && !os.IsNotExist(err) {
		return m, err
	}
	if err == nil {
		if err := json.Unmarshal(data, &m); err != nil {
			return m, fmt.Errorf("%s configuration: %w", name, err)
		}
	}
	if m.Harness == "" {
		m.Harness = "pi"
	}
	if _, err := os.Stat(filepath.Join(dir, "AGENTS.md")); err != nil {
		return m, fmt.Errorf("%s instructions: %w", name, err)
	}
	login := "auth.json"
	if filepath.Base(m.Harness) == "claude" {
		login = ".credentials.json"
	}
	if m.APIKeyEnv == "" {
		m.APIKeyEnv = "ANTHROPIC_API_KEY"
		if filepath.Base(m.Harness) == "codex" {
			m.APIKeyEnv = "CODEX_API_KEY"
		}
	}
	if _, err := os.Stat(filepath.Join(dir, login)); err != nil {
		if !os.IsNotExist(err) {
			return m, err
		}
		if os.Getenv(m.APIKeyEnv) == "" {
			return m, fmt.Errorf("%s cannot sign in: copy a login to %s or set %s", name, filepath.Join(dir, login), m.APIKeyEnv)
		}
	}
	return m, nil
}

func (m machine) command(target, prompt string) *exec.Cmd {
	var args []string
	var configEnv string
	switch filepath.Base(m.Harness) {
	case "claude":
		configEnv = "CLAUDE_CONFIG_DIR"
		args = []string{"--print", "--setting-sources", "user", "--no-session-persistence"}
	case "codex":
		configEnv = "CODEX_HOME"
		args = []string{"exec", "--ephemeral", "--skip-git-repo-check", "--sandbox", "workspace-write",
			"-c", "project_doc_max_bytes=0", "-c", `cli_auth_credentials_store="file"`}
	default:
		configEnv = "PI_CODING_AGENT_DIR"
		args = []string{"--print", "--no-session", "--no-context-files", "--append-system-prompt", filepath.Join(m.dir, "AGENTS.md")}
	}
	if m.Model != "" {
		args = append(args, "--model", m.Model)
	}
	cmd := exec.Command(m.Harness, append(args, prompt)...)
	cmd.Dir = target
	for _, variable := range os.Environ() {
		key, _, _ := strings.Cut(variable, "=")
		if key != "PI_CODING_AGENT_DIR" && key != "CLAUDE_CONFIG_DIR" && key != "CODEX_HOME" {
			cmd.Env = append(cmd.Env, variable)
		}
	}
	cmd.Env = append(cmd.Env, configEnv+"="+m.dir)
	return cmd
}

func runMachine(m machine, target, prompt string) ([]byte, error) {
	cmd := m.command(target, prompt)

	var answer bytes.Buffer
	cmd.Stdout = io.MultiWriter(os.Stdout, &answer)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	for _, line := range slices.Backward(strings.Split(answer.String(), "\n")) {
		if json.Valid([]byte(line)) {
			return []byte(line), nil
		}
	}
	return nil, fmt.Errorf("could not read the machine's result")
}
