package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if err := runCLI(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func runCLI(args []string) error {
	if len(args) == 2 && args[0] == "_serve" {
		return serve(args[1])
	}
	action := "start"
	name := ""
	if len(args) > 0 && (args[0] == "watch" || args[0] == "stop") {
		action = args[0]
		args = args[1:]
		if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
			name = args[0]
			args = args[1:]
		}
	}
	flags := flag.NewFlagSet("factory", flag.ContinueOnError)
	line := flags.String("line", "", "assembly line name within the target")
	run := flags.String("run", "", "run name, unique within the target")
	check := flags.Bool("check-line", false, "validate the assembly line without running machines")
	seed := flags.String("seed", "", "seed file")
	target := flags.String("target", "", "target folder")
	attempts := flags.Int("max-attempts", 3, "maximum attempts per task")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if action == "watch" {
		dir, err := findRunFolder(name, *target)
		if err != nil {
			return err
		}
		watchErr := watchRecord(context.Background(), dir, os.Stdout)
		waitErr := waitRun(name, *target)
		return errors.Join(watchErr, waitErr)
	}
	if *check {
		return runNamed(*run, *line, true, *seed, *target, *attempts)
	}
	if action == "stop" {
		if name != "" && *target == "" {
			return fmt.Errorf("a target is required (--target)")
		}
		_, err := daemonCommand(command{Action: "stop", Name: name, Target: *target}, false)
		return err
	}
	absTarget := *target
	absSeed := *seed
	if absTarget != "" {
		value, err := filepath.Abs(absTarget)
		if err != nil {
			return err
		}
		absTarget = value
	}
	if absSeed != "" {
		value, err := filepath.Abs(absSeed)
		if err != nil {
			return err
		}
		absSeed = value
	}
	_, err := daemonCommand(command{Action: "start", Name: *run, Line: *line, Seed: absSeed, Target: absTarget, MaxAttempts: *attempts}, true)
	if err == nil {
		fmt.Printf("started run %s\n", *run)
	}
	return err
}

func runFactory(lineDir, runDir string, checkOnly bool, seed, target string, maxAttempts int) error {
	return runFactoryContext(context.Background(), lineDir, runDir, checkOnly, seed, target, maxAttempts)
}
func runFactoryContext(ctx context.Context, lineDir, runDir string, checkOnly bool, seed, target string, maxAttempts int) (runErr error) {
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
	log, err := openRunLog(runDir)
	if err != nil {
		return err
	}
	ctx = context.WithValue(ctx, logKey{}, log)
	if err := log.add(event{Kind: "run", State: "running"}); err != nil {
		log.file.Close()
		return err
	}
	defer func() {
		state := "finished"
		detail := ""
		if ctx.Err() != nil {
			state = "stopped"
		} else if runErr != nil {
			state = "failed"
			detail = runErr.Error()
		}
		runErr = errors.Join(runErr, log.add(event{Kind: "run", State: state, Error: detail}), log.file.Close())
		runErr = errors.Join(runErr, commitChanges(target, runDir, "Record run"))
	}()
	record, _ := json.MarshalIndent(runRecord{Seed: seed, Line: filepath.Base(lineDir)}, "", "  ")
	if err := os.WriteFile(filepath.Join(runDir, "run.json"), append(record, '\n'), 0o644); err != nil {
		return err
	}
	if ready, ok := ctx.Value(readyKey{}).(func()); ok {
		ready()
	}
	current, err := line.next("start", nil)
	if err != nil {
		return err
	}
	visits := map[string]int{}
	var findings []string
	var reports map[string]json.RawMessage
	for current != "finish" {
		if err := ctx.Err(); err != nil {
			return err
		}
		if current == line.planner {
			if len(visits) != 0 {
				if err := ctx.Err(); err != nil {
					return err
				}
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
		result, err := invokeMachine(ctx, machines[current], current, target, prompt)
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
			reports, err = runBranchesContext(ctx, machines, branches, target, prompts)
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
	Provider  string `json:"provider"`
	APIKeyEnv string `json:"api_key_env"`
	dir       string
}

func loadMachine(root, name string) (machine, error) {
	dir, err := filepath.Abs(filepath.Join(root, name))
	if err != nil {
		return machine{}, err
	}
	m := machine{Harness: "pi-rpc-acp", dir: dir}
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
		m.Harness = "pi-rpc-acp"
	}
	if _, err := os.Stat(filepath.Join(dir, "AGENTS.md")); err != nil {
		return m, fmt.Errorf("%s instructions: %w", name, err)
	}
	login := "auth.json"
	if filepath.Base(m.Harness) == "claude" || filepath.Base(m.Harness) == "claude-agent-acp" {
		login = ".credentials.json"
	}
	if m.APIKeyEnv == "" {
		m.APIKeyEnv = "ANTHROPIC_API_KEY"
		if filepath.Base(m.Harness) == "codex" || filepath.Base(m.Harness) == "codex-acp" {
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
	if m.Provider == "" {
		m.Provider, _, _ = strings.Cut(m.Model, "/")
		if !strings.Contains(m.Model, "/") {
			m.Provider = "anthropic"
			if filepath.Base(m.Harness) == "codex-acp" || filepath.Base(m.Harness) == "codex" {
				m.Provider = "openai"
			}
		}
	}
	return m, nil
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
