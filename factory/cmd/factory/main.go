package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
)

func main() {
	seed := flag.String("seed", "", "seed file")
	target := flag.String("target", "", "target folder")
	harness := flag.String("harness", "pi", "coding agent executable")
	flag.Parse()

	if *seed == "" || *target == "" {
		fmt.Fprintln(os.Stderr, "--seed and --target are required")
		os.Exit(1)
	}

	prompt := fmt.Sprintf(
		"Read the seed at %s. "+
			"If .factory/plan.md does not exist, write a plan there. "+
			"Otherwise, implement its next unfinished task and mark it done. "+
			"End with JSON containing complete: true or false.",
		*seed,
	)

	cmd := exec.Command(*harness, "--print", "--no-session", prompt)
	cmd.Dir = *target
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
