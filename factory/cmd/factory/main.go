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
	harness := flag.String("harness", "pi", "coding agent executable")
	lens := flag.String("lens", "testability", "validator's review lens")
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
		"Role: planner\nRead the seed at %s. "+
			"Maintain only .factory/plan.md. Create it if missing. "+
			"Do not stage or commit changes; the factory handles commits. "+
			"Mark a task done only after its work is committed. "+
			"End your answer with a single-line JSON object, without Markdown fences, "+
			"with complete: true when no task remains, otherwise complete: false.",
		seedPath,
	)

	for {
		_, planErr := os.Stat(
			filepath.Join(*target, ".factory", "plan.md"),
		)
		payload, err := runMachine(*harness, *target, prompt)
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
				"Role: doer\nRead the seed at %s and .factory/plan.md. "+
					"Implement the next unfinished task. "+
					"Do not stage or commit changes; the factory commits only after validation. "+
					"Leave the parent task unchecked for the planner. "+
					"End your answer with a single-line JSON object describing the work, without Markdown fences.",
				seedPath,
			)

			for attempt := 1; ; attempt++ {
				doer := exec.Command(*harness, "--print", "--no-session", doerPrompt)
				doer.Dir = *target
				doer.Stdout = os.Stdout
				doer.Stderr = os.Stderr
				if err := doer.Run(); err != nil {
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
					"Role: validator\nRead the seed at %s and .factory/plan.md. "+
						"Review the current task's work through this lens: %s. "+
						"Change neither the plan nor the work; do not stage or commit changes. "+
						"End your answer with a single-line JSON object, without Markdown fences, "+
						"with satisfied (a boolean) and findings (an array of strings).\n"+
						"Current task's work:\n%s",
					seedPath, *lens, work,
				)
				verdict, err := runMachine(*harness, *target, validatorPrompt)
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
				doerPrompt += fmt.Sprintf(
					"\nValidator findings: %s\n"+
						"Record each finding as a subtask of the current task in .factory/plan.md, "+
						"address it, and mark the subtask done. Leave the parent task unchecked.",
					strings.Join(validation.Findings, "\n"),
				)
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
			payload, err := runMachine(*harness, *target, prompt)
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

func runMachine(harness, target, prompt string) ([]byte, error) {
	cmd := exec.Command(harness, "--print", "--no-session", prompt)
	cmd.Dir = target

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
