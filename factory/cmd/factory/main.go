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
	seed := flag.String("seed", "", "seed file")
	target := flag.String("target", "", "target folder")
	machinesDir := flag.String("machines", "factory/machines", "machine configuration folder")
	maxAttempts := flag.Int("max-attempts", 3, "maximum attempts per task")
	all := flag.Bool("all", false, "run until complete")
	flag.Parse()

	if *seed == "" || *target == "" {
		fmt.Fprintln(os.Stderr, "--seed and --target are required")
		os.Exit(1)
	}

	seedPath, err := filepath.Abs(*seed)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if _, err := os.Stat(seedPath); err != nil {
		fmt.Fprintln(os.Stderr, "there is no seed:", err)
		os.Exit(1)
	}

	machines := map[string]machine{}
	for _, name := range []string{"planner", "doer", "validator"} {
		m, err := loadMachine(*machinesDir, name)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		machines[name] = m
	}

	if err := os.MkdirAll(*target, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	check := exec.Command(
		"git", "-C", *target, "rev-parse", "--show-toplevel",
	)
	if err := check.Run(); err != nil {
		init := exec.Command("git", "-C", *target, "init")
		init.Stdout = os.Stdout
		init.Stderr = os.Stderr
		if err := init.Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	prompt := fmt.Sprintf(
		"Seed: %s\nPlan: .factory/plan.md\n"+
			"Result: a single-line JSON object with complete (a boolean).",
		seedPath,
	)

	for {
		_, planErr := os.Stat(
			filepath.Join(*target, ".factory", "plan.md"),
		)
		payload, err := runMachine(machines["planner"], *target, prompt)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		var result struct {
			Complete *bool `json:"complete"`
		}

		if err := json.Unmarshal(payload, &result); err != nil ||
			result.Complete == nil {
			fmt.Fprintln(os.Stderr, "could not read the agent's result")
			os.Exit(1)
		}

		if planErr == nil && !*result.Complete {
			doerPrompt := fmt.Sprintf(
				"Seed: %s\nPlan: .factory/plan.md\n"+
					"Result: a single-line JSON object describing the work.",
				seedPath,
			)

			for attempt := 1; ; attempt++ {
				if _, err := runMachine(machines["doer"], *target, doerPrompt); err != nil {
					fmt.Fprintln(os.Stderr, "could not run the doer:", err)
					os.Exit(1)
				}

				if output, err := exec.Command("git", "-C", *target, "add", "--", ".").CombinedOutput(); err != nil {
					fmt.Fprintln(os.Stderr, string(output), err)
					os.Exit(1)
				}
				work, err := exec.Command("git", "-C", *target, "diff", "--cached", "--", ".").Output()
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				validatorPrompt := fmt.Sprintf(
					"Seed: %s\nPlan: .factory/plan.md\n"+
						"Result: a single-line JSON object with satisfied (a boolean) and findings (an array of strings).\n"+
						"Current task's work:\n%s",
					seedPath, work,
				)
				verdict, err := runMachine(machines["validator"], *target, validatorPrompt)
				if err != nil {
					fmt.Fprintln(os.Stderr, "could not run the validator:", err)
					os.Exit(1)
				}
				var validation struct {
					Satisfied *bool    `json:"satisfied"`
					Findings  []string `json:"findings"`
				}
				if err := json.Unmarshal(verdict, &validation); err != nil || validation.Satisfied == nil {
					fmt.Fprintln(os.Stderr, "could not read the validator's result")
					os.Exit(1)
				}
				if *validation.Satisfied {
					break
				}
				if attempt >= *maxAttempts {
					fmt.Fprintln(os.Stderr, "attempt limit reached; validator is not satisfied:", validation.Findings)
					os.Exit(1)
				}
				findings, _ := json.Marshal(validation.Findings)
				doerPrompt += "\nValidator findings: " + string(findings)
			}
		}

		changes, err := exec.Command(
			"git", "-C", *target, "status", "--porcelain", "--", ".",
		).Output()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		if len(changes) > 0 {
			for _, args := range [][]string{
				{"-C", *target, "add", "--", "."},
				{"-C", *target, "commit", "--only",
					"-m", "Factory pass", "--", "."},
			} {
				git := exec.Command("git", args...)
				git.Stdout = os.Stdout
				git.Stderr = os.Stderr
				if err := git.Run(); err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
			}
		}

		if planErr == nil && !*result.Complete {
			payload, err := runMachine(machines["planner"], *target, prompt)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			result.Complete = nil
			if err := json.Unmarshal(payload, &result); err != nil || result.Complete == nil {
				fmt.Fprintln(os.Stderr, "could not read the planner's result")
				os.Exit(1)
			}

			changes, err := exec.Command(
				"git", "-C", *target, "status", "--porcelain", "--", ".factory/plan.md",
			).Output()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if len(changes) > 0 {
				for _, args := range [][]string{
					{"-C", *target, "add", "--", ".factory/plan.md"},
					{"-C", *target, "commit", "--only",
						"-m", "Record completed task", "--", ".factory/plan.md"},
				} {
					git := exec.Command("git", args...)
					git.Stdout = os.Stdout
					git.Stderr = os.Stderr
					if err := git.Run(); err != nil {
						fmt.Fprintln(os.Stderr, err)
						os.Exit(1)
					}
				}
			}
		}

		if !*all {
			return
		}
		if *result.Complete {
			fmt.Println("factory stopped")
			return
		}
	}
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
