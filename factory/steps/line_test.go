package steps

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cucumber/godog"
)

const defaultLine = `digraph assembly_line {
  start -> planner
  planner -> doer [label="not complete"]
  planner -> finish [label="complete"]
  doer -> validator
  validator -> doer [label="not satisfied"]
  validator -> planner [label="satisfied"]
}
`

func (s *scenario) linePath() string {
	return filepath.Join(s.root, "factory", "assembly-lines", "careful", "assembly-line.dot")
}

func (s *scenario) writeLine(text string) error {
	if err := os.MkdirAll(filepath.Dir(s.linePath()), 0o755); err != nil {
		return err
	}
	return os.WriteFile(s.linePath(), []byte(text), 0o644)
}

func (s *scenario) replaceLine(old, replacement string) error {
	data, err := os.ReadFile(s.linePath())
	if err != nil {
		return err
	}
	if !strings.Contains(string(data), old) {
		return fmt.Errorf("line fixture does not contain %q", old)
	}
	return s.writeLine(strings.ReplaceAll(string(data), old, replacement))
}

func registerLineSteps(sc *godog.ScenarioContext, s *scenario) {
	sc.Step(`^the edges from validator are labelled "([^"]*)" and "([^"]*)"$`, func(positive, negative string) error {
		if err := s.replaceLine(`label="not satisfied"`, fmt.Sprintf("label=%q", negative)); err != nil {
			return err
		}
		return s.replaceLine(`label="satisfied"`, fmt.Sprintf("label=%q", positive))
	})
	sc.Step(`^it reports that the result of validator has no field "([^"]*)"$`, func(field string) error {
		want := fmt.Sprintf("result of validator has no field %q", field)
		if s.runErr == nil || !strings.Contains(string(s.output), want) {
			return fmt.Errorf("expected %s, got %v: %s", want, s.runErr, s.output)
		}
		return nil
	})
	sc.Step(`^the planner was called before the doer$`, func() error {
		if err := s.success(); err != nil {
			return err
		}
		data, err := os.ReadFile(filepath.Join(s.root, "bin", "sequence.calls"))
		if err != nil {
			return err
		}
		sequence := strings.Fields(string(data))
		planner, doer := -1, -1
		for index, role := range sequence {
			if role == "planner" && planner == -1 {
				planner = index
			}
			if role == "doer" && doer == -1 {
				doer = index
			}
		}
		if planner == -1 || doer == -1 || planner >= doer {
			return fmt.Errorf("planner did not precede doer: %v", sequence)
		}
		return nil
	})
	sc.Step(`^each new work commit contains the work for one task$`, func() error {
		if err := s.success(); err != nil {
			return err
		}
		commits, err := s.workCommits()
		if err != nil {
			return err
		}
		if len(commits) == 0 {
			return fmt.Errorf("no work commits")
		}
		seen := map[string]bool{}
		for _, commit := range commits {
			files, err := s.productFiles(commit)
			if err != nil {
				return err
			}
			if len(files) != 1 || (files[0] != "alpha.txt" && files[0] != "beta.txt" && files[0] != "gamma.txt") || seen[files[0]] {
				return fmt.Errorf("expected one distinct task per work commit, got %v in %s", files, commit)
			}
			seen[files[0]] = true
		}
		return nil
	})
	sc.Step(`^no new commit contains the work for the first task$`, func() error {
		if err := s.success(); err != nil {
			return err
		}
		commits, err := s.workCommits()
		if err != nil {
			return err
		}
		for _, commit := range commits {
			files, err := s.productFiles(commit)
			if err != nil {
				return err
			}
			for _, file := range files {
				if file == "alpha.txt" {
					return fmt.Errorf("first task was committed again: %s", commit)
				}
			}
		}
		return nil
	})
	sc.Step(`^this assembly line:$`, func(doc *godog.DocString) error { return s.writeLine(doc.Content) })
	sc.Step(`^the factory reads the assembly line$`, func() error { return s.run(true, false) })
	sc.Step(`^it accepts it$`, func() error {
		if err := s.success(); err != nil {
			return err
		}
		if !strings.Contains(string(s.output), "assembly line accepted") {
			return fmt.Errorf("no line acceptance reported: %s", s.output)
		}
		return nil
	})
	sc.Step(`^it refuses it$`, func() error {
		if !s.finished || s.runErr == nil {
			return fmt.Errorf("expected assembly line refusal, got %v: %s", s.runErr, s.output)
		}
		return nil
	})
	sc.Step(`^the validator has been taken out, so the doer goes straight to the planner$`, func() error {
		data, err := os.ReadFile(s.linePath())
		if err != nil {
			return err
		}
		var lines []string
		for _, line := range strings.Split(string(data), "\n") {
			if strings.Contains(line, "doer -> validator") {
				line = "  doer -> planner"
			} else if strings.Contains(line, "validator ->") {
				continue
			}
			lines = append(lines, line)
		}
		return s.writeLine(strings.Join(lines, "\n"))
	})
	sc.Step(`^"([^"]*)" is misspelt "([^"]*)" throughout the assembly line$`, s.replaceLine)
	sc.Step(`^the edge from validator to planner has been taken out$`, func() error {
		data, err := os.ReadFile(s.linePath())
		if err != nil {
			return err
		}
		var lines []string
		for _, line := range strings.Split(string(data), "\n") {
			if !strings.Contains(line, "validator -> planner") {
				lines = append(lines, line)
			}
		}
		return s.writeLine(strings.Join(lines, "\n"))
	})
	sc.Step(`^it reports that it has no machine called "([^"]*)"$`, func(name string) error {
		if !strings.Contains(string(s.output), fmt.Sprintf("no machine called %q", name)) {
			return fmt.Errorf("expected missing machine %s: %s", name, s.output)
		}
		return nil
	})
	sc.Step(`^it reports that finish cannot be reached from validator$`, func() error {
		if !strings.Contains(string(s.output), "finish cannot be reached from validator") {
			return fmt.Errorf("expected unreachable finish from validator: %s", s.output)
		}
		return nil
	})
}
