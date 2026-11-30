package steps

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cucumber/godog"
)

type fixtureRun struct {
	name, line, target, targetArg, seed string
	tasks                               []string
	snapshot                            string
}

func mustRelative(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		panic(err)
	}
	return rel
}

func (s *scenario) selectRun(name string) error {
	r, ok := s.runs[name]
	if !ok {
		return fmt.Errorf("unknown fixture run %q", name)
	}
	s.runName, s.lineName = r.name, r.line
	s.target, s.targetArg, s.seed = r.target, r.targetArg, r.seed
	return nil
}

func registerRunSteps(sc *godog.ScenarioContext, s *scenario) {
	sc.Step(`^a new target, with a seed describing a game of (Tetris|Snake)$`, func(game string) error {
		s.target = filepath.Join(s.root, game)
		s.targetArg = game
		s.seed = game + "-seed.md"
		if err := os.MkdirAll(s.target, 0o755); err != nil {
			return err
		}
		if err := s.writeSeed("Build a terminal game of " + game + ".\n"); err != nil {
			return err
		}
		return s.prepareMachines()
	})
	sc.Step(`^the target has an assembly line "([^"]*)" on which the doer's work is validated$`, func(line string) error {
		s.lineName = line
		return s.prepareMachines()
	})
	sc.Step(`^a run named "([^"]*)", on the "([^"]*)" line, with that seed and target$`, func(name, line string) {
		if s.runs == nil {
			s.runs = map[string]*fixtureRun{}
		}
		s.runName, s.lineName = name, line
		s.runs[name] = &fixtureRun{name: name, line: line, target: s.target, targetArg: s.targetArg, seed: s.seed}
	})
	sc.Step(`^the factory runs the "([^"]*)" run$`, func(name string) error {
		// Preserve an explicit missing-target Given on the current run.
		missingTarget := s.targetArg == ""
		if err := s.selectRun(name); err != nil {
			return err
		}
		if missingTarget {
			s.targetArg = ""
		}
		if err := s.run(false, false); err != nil {
			return err
		}
		if s.runErr == nil {
			snapshot, err := s.snapshot(s.target)
			if err != nil {
				return err
			}
			s.runs[name].snapshot = snapshot
		}
		return nil
	})
	sc.Step(`^the target has an assembly line "([^"]*)" on which the doer goes straight to the planner$`, func(line string) error {
		previous := s.lineName
		s.lineName = line
		defer func() { s.lineName = previous }()
		if err := s.prepareMachines(); err != nil {
			return err
		}
		return s.removeValidator()
	})
	sc.Step(`^the validator has been taken out of the "([^"]*)" line, so the doer goes straight to the planner$`, func(line string) error {
		previous := s.lineName
		s.lineName = line
		defer func() { s.lineName = previous }()
		return s.removeValidator()
	})
	sc.Step(`^"([^"]*)" is misspelt "([^"]*)" throughout the "([^"]*)" line$`, func(old, replacement, line string) error {
		previous := s.lineName
		s.lineName = line
		defer func() { s.lineName = previous }()
		return s.replaceLine(old, replacement)
	})
	sc.Step(`^on the "([^"]*)" line, the doer's AGENTS\.md says "([^"]*)"$`, func(line, text string) error {
		previous := s.lineName
		s.lineName = line
		defer func() { s.lineName = previous }()
		return s.instructions("doer", text)
	})
	sc.Step(`^a plan for each run with three tasks of its own, none of them done$`, func() error {
		selected := s.runName
		defer func() { _ = s.selectRun(selected); s.taskPrefix = "" }()
		for name, r := range s.runs {
			if err := s.selectRun(name); err != nil {
				return err
			}
			s.taskPrefix = name + "-"
			r.tasks = []string{name + "-alpha", name + "-beta", name + "-gamma"}
			if err := s.preparePlan(0); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the "([^"]*)" line has been copied into the target$`, func(line string) error {
		var source string
		for _, r := range s.runs {
			if r.target != s.target {
				source = filepath.Join(r.target, ".assembly-lines", line)
				break
			}
		}
		if source == "" {
			return fmt.Errorf("no source target for line %s", line)
		}
		destination := filepath.Join(s.target, ".assembly-lines", line)
		if err := os.RemoveAll(destination); err != nil {
			return err
		}
		if err := os.CopyFS(destination, os.DirFS(source)); err != nil {
			return err
		}
		return os.RemoveAll(filepath.Join(destination, "runs"))
	})
	sc.Step(`^the "([^"]*)" run has been started$`, func(name string) error {
		if err := s.selectRun(name); err != nil {
			return err
		}
		if err := s.preparePlan(3); err != nil {
			return err
		}
		if err := s.run(false, false); err != nil {
			return err
		}
		return s.success()
	})
	sc.Step(`^the factory runs the "([^"]*)" run, given only its name and target$`, func(name string) error {
		if err := s.selectRun(name); err != nil {
			return err
		}
		s.onlyIdentity = true
		defer func() { s.onlyIdentity = false }()
		return s.run(false, false)
	})
	sc.Step(`^the factory runs the "([^"]*)" run on the "([^"]*)" line$`, func(name, line string) error {
		if err := s.selectRun(name); err != nil {
			return err
		}
		s.lineName = line
		defer func() { s.lineName = s.runs[name].line }()
		return s.run(false, false)
	})
	sc.Step(`^the factory refuses$`, func() error {
		if !s.finished || s.runErr == nil {
			return fmt.Errorf("expected refusal: %s", s.output)
		}
		return nil
	})
	sc.Step(`^it says the "([^"]*)" run already has a line$`, func(name string) error {
		if s.runErr == nil || !strings.Contains(string(s.output), fmt.Sprintf("run %q already has a line", name)) {
			return fmt.Errorf("missing immutable line error: %s", s.output)
		}
		return nil
	})
	sc.Step(`^the validator has been called twice$`, func() error { return s.checkMachineCalls("validator", 2) })
	sc.Step(`^the validator was (called|not called) for the "([^"]*)" run$`, func(expect, name string) error {
		if err := s.success(); err != nil {
			return err
		}
		r := s.runs[name]
		prompt, err := s.recordedPrompts("validator")
		if err != nil {
			return err
		}
		folder := filepath.Join(r.target, ".assembly-lines", r.line, "runs", name)
		called := strings.Contains(prompt, "Run folder: "+folder+"\n")
		if called != (expect == "called") {
			return fmt.Errorf("validator called=%t for %s", called, name)
		}
		return nil
	})
	sc.Step(`^the validator was pointed at the run's folder$`, func() error { return s.promptContains("validator", "Run folder: "+s.runFolder()) })
	sc.Step(`^the plan is plan\.md in the "([^"]*)" line's runs folder, under (\S+)$`, func(line, name string) error {
		want := filepath.Join(s.target, ".assembly-lines", line, "runs", name, "plan.md")
		if s.planPath() != want {
			return fmt.Errorf("wrong plan path: %s", s.planPath())
		}
		return s.checkCommittedPlan()
	})
	sc.Step(`^each run has its own plan$`, func() error {
		selected := s.runName
		defer func() { _ = s.selectRun(selected) }()
		seen := map[string]bool{}
		for name := range s.runs {
			if err := s.selectRun(name); err != nil {
				return err
			}
			if seen[s.planPath()] {
				return fmt.Errorf("shared plan path")
			}
			seen[s.planPath()] = true
			if err := s.checkAllTasks(true); err != nil {
				return err
			}
			if err := s.checkCommittedPlan(); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^each target holds only its own run's work$`, s.checkRunProducts)
	sc.Step(`^the run's folder has no uncommitted changes$`, func() error {
		if !s.finished {
			return fmt.Errorf("factory timed out")
		}
		status, err := s.git(s.target, "status", "--porcelain", "--untracked-files=all", "--", s.runFolder())
		if err != nil {
			return err
		}
		if status != "" {
			return fmt.Errorf("run folder is dirty: %s", status)
		}
		return nil
	})
	sc.Step(`^the run's folder has been committed in commits of its own$`, s.checkRunCommits)
}

func (s *scenario) removeValidator() error {
	if err := s.replaceLine("doer -> validator", "doer -> planner"); err != nil {
		return err
	}
	data, err := os.ReadFile(s.linePath())
	if err != nil {
		return err
	}
	var lines []string
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.Contains(line, "validator ->") {
			lines = append(lines, line)
		}
	}
	return s.writeLine(strings.Join(lines, "\n"))
}

func (s *scenario) checkRunProducts() error {
	if err := s.success(); err != nil {
		return err
	}
	selected := s.runName
	defer func() { _ = s.selectRun(selected) }()
	for name, r := range s.runs {
		if r.snapshot != "" {
			after, err := s.snapshot(r.target)
			if err != nil {
				return err
			}
			if after != r.snapshot {
				return fmt.Errorf("target for %s changed after its invocation", name)
			}
		}
		if err := s.selectRun(name); err != nil {
			return err
		}
		tasks := r.tasks
		if tasks == nil {
			tasks = []string{"alpha", "beta"}
		}
		for _, task := range tasks {
			data, err := s.git(s.target, "show", "HEAD:"+s.repoPath(task+".txt"))
			if err != nil {
				return err
			}
			if !strings.Contains(data, r.seed) {
				return fmt.Errorf("%s work did not use its seed: %s", name, data)
			}
		}
		for other, foreign := range s.runs {
			if other == name || foreign.target == r.target {
				continue
			}
			for _, task := range foreign.tasks {
				if _, err := os.Stat(filepath.Join(s.target, task+".txt")); !os.IsNotExist(err) {
					return fmt.Errorf("foreign product %s in %s", task, name)
				}
			}
		}
	}
	return nil
}

func (s *scenario) checkRunCommits() error {
	if err := s.success(); err != nil {
		return err
	}
	history, err := s.git(s.target, "rev-list", strings.TrimSpace(s.beforeTargetHead)+"..HEAD", "--", s.runFolder())
	if err != nil {
		return err
	}
	if len(strings.Fields(history)) == 0 {
		return fmt.Errorf("no new run commits")
	}
	for _, commit := range strings.Fields(history) {
		files, err := s.git(s.target, "diff-tree", "--no-commit-id", "--name-only", "-r", commit)
		if err != nil {
			return err
		}
		prefix := s.repoPath(filepath.ToSlash(mustRelative(s.target, s.runFolder()))) + "/"
		for _, file := range strings.Split(strings.TrimSpace(files), "\n") {
			if !strings.HasPrefix(file, prefix) {
				return fmt.Errorf("run commit includes other files: %s", files)
			}
		}
	}
	for _, name := range []string{"plan.md", "notes.log", "run.json"} {
		if _, err := s.git(s.target, "cat-file", "-e", "HEAD:"+s.repoPath(filepath.ToSlash(mustRelative(s.target, filepath.Join(s.runFolder(), name))))); err != nil {
			return err
		}
	}
	return nil
}
