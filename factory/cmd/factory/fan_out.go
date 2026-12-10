package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

var errNoResult = errors.New("no JSON result")

func invokeMachine(ctx context.Context, m machine, name, target, prompt string) (map[string]json.RawMessage, error) {
	payload, err := runMachineContext(ctx, m, target, prompt)
	if errors.Is(err, errNoResult) {
		return nil, fmt.Errorf("could not read %s's result: %w", name, err)
	}
	if err != nil {
		return nil, fmt.Errorf("could not run %s: %w", name, err)
	}
	var result map[string]json.RawMessage
	if err := json.Unmarshal(payload, &result); err != nil || result == nil {
		return nil, fmt.Errorf("could not read %s's result: expected a JSON object", name)
	}
	return result, nil
}

func runBranches(machines map[string]machine, branches []string, target string, prompts map[string]string) (map[string]json.RawMessage, error) {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	return runBranchesContext(ctx, machines, branches, target, prompts)
}
func runBranchesContext(parent context.Context, machines map[string]machine, branches []string, target string, prompts map[string]string) (map[string]json.RawMessage, error) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	type answer struct {
		name   string
		result map[string]json.RawMessage
		err    error
	}
	answers := make(chan answer, len(branches))
	for _, name := range branches {
		go func() {
			result, err := invokeMachine(ctx, machines[name], name, target, prompts[name])
			answers <- answer{name, result, err}
		}()
	}
	reports := map[string]json.RawMessage{}
	var failed error
	for range branches {
		answer := <-answers
		if answer.err != nil && failed == nil {
			failed = answer.err
			cancel()
		}
		if answer.err == nil {
			data, err := json.Marshal(answer.result)
			if err != nil {
				return nil, err
			}
			reports[answer.name] = data
		}
	}
	return reports, failed
}
