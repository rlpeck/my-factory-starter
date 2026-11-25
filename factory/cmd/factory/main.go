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
		"Read the seed at %s. "+
			"If .factory/plan.md does not exist, write a plan there. "+
			"Otherwise, implement its next unfinished task and mark it done. "+
			"End with JSON containing complete: true or false.",
		seedPath,
	)

	for {
		cmd := exec.Command(*harness, "--print", "--no-session", prompt)
		cmd.Dir = *target
		var answer bytes.Buffer
		cmd.Stdout = io.MultiWriter(os.Stdout, &answer)
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		var payload []byte
		lines := strings.Split(answer.String(), "\n")
		for _, l := range slices.Backward(lines) {
			if line := []byte(l); json.Valid(line) {
				payload = line
				break
			}
		}

		var result struct {
			Complete *bool `json:"complete"`
		}

		if err := json.Unmarshal(payload, &result); err != nil ||
			result.Complete == nil {
			fmt.Fprintln(os.Stderr, "could not read the agent's result")
			os.Exit(1)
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

		if !*all {
			return
		}
		if *result.Complete {
			fmt.Println("factory stopped")
			return
		}
	}
}
