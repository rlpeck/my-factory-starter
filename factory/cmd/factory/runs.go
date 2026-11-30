package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type runRecord struct {
	Seed string `json:"seed"`
	Line string `json:"line"`
}

func validName(name string) bool {
	return name != "" && name != "." && name != ".." && filepath.Base(name) == name && !filepath.IsAbs(name)
}

func runNamed(name, line string, checkOnly bool, seed, target string, maxAttempts int) error {
	if target == "" {
		return fmt.Errorf("a target is required (--target)")
	}
	target, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	if checkOnly {
		if !validName(line) {
			return fmt.Errorf("an assembly line name is required (--line)")
		}
		return runFactory(filepath.Join(target, ".assembly-lines", line), "", true, "", target, maxAttempts)
	}
	if !validName(name) {
		return fmt.Errorf("a run name is required (--run), without path components")
	}
	if maxAttempts < 1 {
		return fmt.Errorf("max-attempts must be positive")
	}
	if line != "" && !validName(line) {
		return fmt.Errorf("invalid assembly line name %q", line)
	}
	if seed != "" {
		seed, err = filepath.Abs(seed)
		if err != nil {
			return err
		}
	}
	// Search by target and run name; no registry lives in the factory.
	entries, err := os.ReadDir(filepath.Join(target, ".assembly-lines"))
	if err != nil {
		return fmt.Errorf("target assembly lines: %w", err)
	}
	var found *runRecord
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		path := filepath.Join(target, ".assembly-lines", entry.Name(), "runs", name, "run.json")
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if found != nil {
			return fmt.Errorf("run %q exists on multiple lines", name)
		}
		var record runRecord
		if err := json.Unmarshal(data, &record); err != nil {
			return fmt.Errorf("run %q: %w", name, err)
		}
		if record.Line != entry.Name() || !filepath.IsAbs(record.Seed) {
			return fmt.Errorf("invalid settings for run %q", name)
		}
		found = &record
	}
	if found != nil {
		if line != "" && line != found.Line {
			return fmt.Errorf("run %q already has a line: %s", name, found.Line)
		}
		if seed != "" && seed != found.Seed {
			return fmt.Errorf("run %q already has a seed: %s", name, found.Seed)
		}
		line, seed = found.Line, found.Seed
	}
	if !validName(line) {
		return fmt.Errorf("a new run requires --line")
	}
	if seed == "" {
		return fmt.Errorf("there is no seed: a new run requires --seed")
	}
	info, err := os.Stat(seed)
	if err != nil {
		return fmt.Errorf("there is no seed: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("seed must be a file")
	}
	lineDir := filepath.Join(target, ".assembly-lines", line)
	return runFactory(lineDir, filepath.Join(lineDir, "runs", name), false, seed, target, maxAttempts)
}
