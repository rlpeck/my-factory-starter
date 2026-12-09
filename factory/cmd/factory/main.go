package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

func main() {
	lineDir := flag.String("line", "", "assembly line name within the target")
	runName := flag.String("run", "", "run name, unique within the target")
	checkLine := flag.Bool("check-line", false, "validate the assembly line without running machines")
	seed := flag.String("seed", "", "seed file")
	target := flag.String("target", "", "target folder")
	maxAttempts := flag.Int("max-attempts", 3, "maximum attempts per task")
	flag.Parse()
	if err := runNamed(*runName, *lineDir, *checkLine, *seed, *target, *maxAttempts); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runFactory(lineDir, runDir string, checkOnly bool, seed, target string, maxAttempts int) (runErr error) {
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
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return err
	}
	defer func() { runErr = errors.Join(runErr, commitChanges(target, runDir, "Record run")) }()
	record, _ := json.MarshalIndent(runRecord{Seed: seed, Line: filepath.Base(lineDir)}, "", "  ")
	if err := os.WriteFile(filepath.Join(runDir, "run.json"), append(record, '\n'), 0o644); err != nil {
		return err
	}
	current, err := line.next("start", nil)
	if err != nil {
		return err
	}
	visits := map[string]int{}
	var findings []string
	var reports map[string]json.RawMessage
	for current != "finish" {
		if current == line.planner {
			if len(visits) != 0 {
				if err := commitWork(target); err != nil {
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
		work, err := pendingWork(target)
		if err != nil {
			return err
		}
		prompt := taskPrompt(seed, runDir, string(work), findings, line.fields(current))
		if reports != nil {
			data, err := json.Marshal(reports)
			if err != nil {
				return err
			}
			prompt = fmt.Sprintf("Branch results: %s\n%s", data, resultRequest(line.fields(current)))
			reports = nil
		}
		result, err := invokeMachine(context.Background(), machines[current], current, target, prompt)
		if err != nil {
			return err
		}
		if branches, meeting := line.fanOut(current); len(branches) > 0 {
			work, err := pendingWork(target)
			if err != nil {
				return err
			}
			prompts := map[string]string{}
			for _, branch := range branches {
				prompts[branch] = taskPrompt(seed, runDir, string(work), findings, line.fields(branch))
			}
			reports, err = runBranches(machines, branches, target, prompts)
			if err != nil {
				return err
			}
			current = meeting
			continue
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
			if err := commitChanges(target, runDir, "Record run"); err != nil {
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
	return commitPaths(target, message, []string{path})
}

func commitWork(target string) error {
	return commitPaths(target, "Factory task", []string{".", ":(exclude).assembly-lines"})
}

func commitPaths(target, message string, paths []string) error {
	changes, err := gitOutput(target, append([]string{"status", "--porcelain", "--"}, paths...)...)
	if err != nil || len(changes) == 0 {
		return err
	}
	if _, err := gitOutput(target, append([]string{"add", "--"}, paths...)...); err != nil {
		return err
	}
	output, err := gitOutput(target, append([]string{"commit", "--only", "-m", message, "--"}, paths...)...)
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

func (m machine) command(ctx context.Context, target, prompt string) *exec.Cmd {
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
	cmd := exec.CommandContext(ctx, m.Harness, append(args, prompt)...)
	if ctx.Done() != nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	}
	cmd.WaitDelay = time.Second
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
	return runMachineContext(context.Background(), m, target, prompt)
}

func runMachineContext(ctx context.Context, m machine, target, prompt string) ([]byte, error) {
	cmd := m.command(ctx, target, prompt)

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
	return nil, errNoResult
}

func pendingWork(target string) ([]byte, error) {
	if _, err := gitOutput(target, "add", "--", ".", ":(exclude).assembly-lines"); err != nil {
		return nil, err
	}
	return gitOutput(target, "diff", "--cached", "--", ".", ":(exclude).assembly-lines")
}

func resultRequest(fields []string) string {
	names, _ := json.Marshal(fields)
	return fmt.Sprintf("Result: a single-line JSON object with these boolean fields: %s, and findings (an array of strings, if any).", names)
}

func taskPrompt(seed, runDir, work string, findings []string, fields []string) string {
	feedback, _ := json.Marshal(findings)
	return fmt.Sprintf("Seed: %s\nPlan: %s\nRun folder: %s\nCurrent task's work:\n%s\nValidator findings: %s\n%s", seed, filepath.Join(runDir, "plan.md"), runDir, work, feedback, resultRequest(fields))
}
