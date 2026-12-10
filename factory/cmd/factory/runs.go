package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func findRunFolder(name, target string) (string, error) {
	if target == "" {
		return "", fmt.Errorf("a target is required (--target)")
	}
	if !validName(name) {
		return "", fmt.Errorf("a run name is required")
	}
	target, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(filepath.Join(target, ".assembly-lines"))
	if err != nil {
		return "", err
	}
	found := ""
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(target, ".assembly-lines", entry.Name(), "runs", name)
		if _, err := os.Stat(filepath.Join(dir, "run.json")); os.IsNotExist(err) {
			continue
		} else if err != nil {
			return "", err
		}
		if found != "" {
			return "", fmt.Errorf("run %q exists on multiple lines", name)
		}
		found = dir
	}
	if found == "" {
		return "", fmt.Errorf("no run %q in target", name)
	}
	return found, nil
}

type runRecord struct {
	Seed string `json:"seed"`
	Line string `json:"line"`
}

func validName(name string) bool {
	return name != "" && name != "." && name != ".." && filepath.Base(name) == name && !filepath.IsAbs(name)
}

type runConfig struct {
	Name, Line, Seed, Target string
	MaxAttempts              int
	LineDir, RunDir          string
}

func runNamed(name, line string, checkOnly bool, seed, target string, maxAttempts int) error {
	if checkOnly {
		if target == "" {
			return fmt.Errorf("a target is required (--target)")
		}
		if !validName(line) {
			return fmt.Errorf("an assembly line name is required (--line)")
		}
		target, err := filepath.Abs(target)
		if err != nil {
			return err
		}
		return runFactory(filepath.Join(target, ".assembly-lines", line), "", true, "", target, maxAttempts)
	}
	cfg, err := resolveRun(name, line, seed, target, maxAttempts)
	if err != nil {
		return err
	}
	return executeRun(context.Background(), cfg)
}
func executeRun(ctx context.Context, cfg runConfig) error {
	return runFactoryContext(ctx, cfg.LineDir, cfg.RunDir, false, cfg.Seed, cfg.Target, cfg.MaxAttempts)
}
func validateRun(cfg runConfig) error {
	line, err := readLine(cfg.LineDir)
	if err != nil {
		return err
	}
	for _, name := range line.nodes {
		if name == "start" || name == "finish" {
			continue
		}
		if _, err := loadMachine(filepath.Join(cfg.LineDir, "machines"), name); err != nil {
			return err
		}
	}
	return nil
}
func resolveRun(name, line, seed, target string, maxAttempts int) (runConfig, error) {
	var cfg runConfig
	if target == "" {
		return cfg, fmt.Errorf("a target is required (--target)")
	}
	target, err := filepath.Abs(target)
	if err != nil {
		return cfg, err
	}

	if !validName(name) {
		return cfg, fmt.Errorf("a run name is required (--run), without path components")
	}
	if maxAttempts < 1 {
		return cfg, fmt.Errorf("max-attempts must be positive")
	}
	if line != "" && !validName(line) {
		return cfg, fmt.Errorf("invalid assembly line name %q", line)
	}
	if seed != "" {
		seed, err = filepath.Abs(seed)
		if err != nil {
			return cfg, err
		}
	}
	// Search by target and run name; no registry lives in the factory.
	entries, err := os.ReadDir(filepath.Join(target, ".assembly-lines"))
	if err != nil {
		return cfg, fmt.Errorf("target assembly lines: %w", err)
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
			return cfg, err
		}
		if found != nil {
			return cfg, fmt.Errorf("run %q exists on multiple lines", name)
		}
		var record runRecord
		if err := json.Unmarshal(data, &record); err != nil {
			return cfg, fmt.Errorf("run %q: %w", name, err)
		}
		if record.Line != entry.Name() || !filepath.IsAbs(record.Seed) {
			return cfg, fmt.Errorf("invalid settings for run %q", name)
		}
		found = &record
	}
	if found != nil {
		if line != "" && line != found.Line {
			return cfg, fmt.Errorf("run %q already has a line: %s", name, found.Line)
		}
		if seed != "" && seed != found.Seed {
			return cfg, fmt.Errorf("run %q already has a seed: %s", name, found.Seed)
		}
		line, seed = found.Line, found.Seed
	}
	if !validName(line) {
		return cfg, fmt.Errorf("a new run requires --line")
	}
	if seed == "" {
		return cfg, fmt.Errorf("there is no seed: a new run requires --seed")
	}
	info, err := os.Stat(seed)
	if err != nil {
		return cfg, fmt.Errorf("there is no seed: %w", err)
	}
	if info.IsDir() {
		return cfg, fmt.Errorf("seed must be a file")
	}
	lineDir := filepath.Join(target, ".assembly-lines", line)
	return runConfig{Name: name, Line: line, Seed: seed, Target: target, MaxAttempts: maxAttempts, LineDir: lineDir, RunDir: filepath.Join(lineDir, "runs", name)}, nil
}
