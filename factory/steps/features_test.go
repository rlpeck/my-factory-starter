package steps

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cucumber/godog"
)

var tags = flag.String("tags", "~@real-agent", "Gherkin tag expression")
var featurePath = flag.String("features", "../spec/features", "feature folder or file:line")

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		Name:                "factory",
		ScenarioInitializer: func(sc *godog.ScenarioContext) { InitializeScenario(sc, t) },
		Options: &godog.Options{
			Format: "pretty", Paths: []string{*featurePath}, Tags: *tags,
			Strict: true, NoColors: true, TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("feature suite did not pass")
	}
}

func InitializeScenario(sc *godog.ScenarioContext, t *testing.T) {
	s := &scenario{t: t, snapshots: map[string]string{}}
	registerLineSteps(sc, s)
	registerRunSteps(sc, s)
	registerFanSteps(sc, s)
	registerWatchingSteps(sc, s)

	sc.Step(`^a copy of the factory$`, s.copyFactory)
	sc.Step(`^a new target$`, func() error {
		s.target = filepath.Join(s.root, "target")
		s.targetArg = "target"
		return os.MkdirAll(s.target, 0o755)
	})
	sc.Step(`^a seed describing a game of Tetris$`, func() error {
		s.seed = "seed.md"
		return s.writeSeed("Build a colorful terminal game of Tetris. Start it with npm start. Keep the display within 24 rows.\n")
	})
	sc.Step(`^the planner plans the tasks alpha and beta$`, s.installAgent)
	sc.Step(`^the doer does the next task in the plan$`, func() { s.doerEnabled = true })
	sc.Step(`^the validator is always satisfied$`, func() { s.validatorMode = "always" })
	sc.Step(`^no harness is chosen for the validator$`, func() error {
		return s.configure("validator", "harness", "")
	})
	sc.Step(`^the doer's AGENTS\.md says "([^"]*)"$`, func(text string) error {
		return s.instructions("doer", text)
	})
	sc.Step(`^the validator's AGENTS\.md says "([^"]*)"$`, func(text string) error {
		return s.instructions("validator", text)
	})
	sc.Step(`^the doer was given "([^"]*)"$`, func(text string) error {
		s.lastPromptRole = "doer"
		return s.promptContains("doer", text)
	})
	sc.Step(`^it was not given "([^"]*)"$`, func(text string) error {
		role := s.lastPromptRole
		if role == "" {
			return fmt.Errorf("no preceding machine prompt assertion")
		}
		prompt, err := s.machinePrompt(role)
		if err != nil {
			return err
		}
		if strings.Contains(prompt, text) {
			return fmt.Errorf("%s received another machine's instructions: %s", role, prompt)
		}
		return nil
	})
	sc.Step(`^the doer has its own login$`, func() error { return s.ownLogin("doer") })
	sc.Step(`^the doer has no login$`, func() error {
		err := os.Remove(filepath.Join(s.machineDir("doer"), "auth.json"))
		if os.IsNotExist(err) {
			return nil
		}
		return err
	})
	sc.Step(`^there is an API key for the doer's provider$`, func() { s.apiKey = "fixture-api-key" })
	sc.Step(`^there is no API key for the doer's provider$`, func() { s.apiKey = "" })
	sc.Step(`^the doer signed in with its own login$`, func() error { return s.checkAuth("login") })
	sc.Step(`^the doer signed in with the API key$`, func() error { return s.checkAuth("api-key") })
	sc.Step(`^the doer's login is ignored by Git$`, s.checkLoginIgnored)
	sc.Step(`^it reports that the doer cannot sign in$`, func() error {
		if !s.finished || s.runErr == nil || !strings.Contains(string(s.output), "doer cannot sign in") {
			return fmt.Errorf("expected doer sign-in failure; got %v: %s", s.runErr, s.output)
		}
		return nil
	})
	sc.Step(`^the doer cannot be run$`, func() { s.doerUnavailable = true })
	sc.Step(`^no plan$`, func() error { return os.RemoveAll(s.planPath()) })
	sc.Step(`^a plan with three tasks, none of them done$`, func() error { return s.preparePlan(0) })
	sc.Step(`^a plan whose first task is done$`, func() error { return s.preparePlan(1) })
	sc.Step(`^a plan in which every task is done$`, func() error { return s.preparePlan(3) })
	sc.Step(`^the doer writes a file called SENTINEL$`, func() { s.sentinel = true })
	sc.Step(`^the planner keeps its plan in prose$`, func() { s.prosePlan = true })
	sc.Step(`^the doer keeps its plan in prose$`, func() { s.prosePlan = true })
	sc.Step(`^the validator answers in prose, with no result$`, func() { s.badResult = true })
	sc.Step(`^the validator says "([^"]*)" before its result$`, func(text string) { s.chatter = text })
	sc.Step(`^no seed is chosen$`, func() { s.seed = "" })
	sc.Step(`^the seed has been deleted$`, func() error { return os.Remove(filepath.Join(s.root, s.seed)) })
	sc.Step(`^no target is chosen$`, func() { s.targetArg = "" })
	sc.Step(`^the target folder does not exist$`, func() error { return os.RemoveAll(s.target) })
	sc.Step(`^the target is outside any Git repository$`, func() error {
		previousTarget := s.target
		s.target = filepath.Join(t.TempDir(), "standalone")
		if err := os.CopyFS(s.target, os.DirFS(previousTarget)); err != nil {
			return err
		}
		if r := s.runs[s.runName]; r != nil {
			r.target = s.target
			r.targetArg = s.target
		}
		s.targetArg = s.target
		// The line is present, but the factory must initialize Git here.
		_, err := s.git(filepath.Dir(s.target), "rev-parse", "--show-toplevel")
		if err == nil {
			return fmt.Errorf("standalone fixture unexpectedly belongs to a repository")
		}
		return nil
	})
	sc.Step(`^the factory has staged and unstaged changes$`, s.prepareUnrelatedChanges)

	sc.Step(`^the factory runs$`, func() error { return s.run(false, false) })
	sc.Step(`^the factory builds the target "([^"]*)" to completion$`, func(name string) error {
		s.target = filepath.Join(s.root, name)
		s.targetArg = name
		if err := s.run(false, false); err != nil {
			return err
		}
		if err := s.success(); err != nil {
			return err
		}
		if _, exists := s.snapshots[name]; !exists {
			snapshot, err := s.snapshot(s.target)
			if err != nil {
				return err
			}
			s.snapshots[name] = snapshot
		}
		return nil
	})
	sc.Step(`^the factory builds the same target using its absolute path$`, func() error {
		if err := s.run(false, true); err != nil {
			return err
		}
		return s.success()
	})

	sc.Step(`^pi has been called$`, func() error { return s.wasCalled(filepath.Join(s.root, "bin", "pi-rpc-acp")) })
	sc.Step(`^the doer's chosen harness has been called$`, func() error {
		if err := s.success(); err != nil {
			return err
		}
		data, err := os.ReadFile(s.roleExecutable("doer") + ".doer.calls")
		if err != nil || strings.TrimSpace(string(data)) == "" {
			return fmt.Errorf("no calls to the doer's chosen harness: %v", err)
		}
		return nil
	})
	sc.Step(`^pi has not been called$`, func() error { return absent(filepath.Join(s.root, "bin", "pi.calls")) })
	sc.Step(`^no agent has been called$`, func() error {
		for _, name := range []string{"pi-rpc-acp", "test-agent", "fan-agent"} {
			if err := absent(filepath.Join(s.root, "bin", name+".calls")); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the doer has been called once$`, func() error { return s.checkMachineCalls("doer", 1) })
	sc.Step(`^the doer has been called twice$`, func() error { return s.checkMachineCalls("doer", 2) })
	sc.Step(`^the doer has been called three times$`, func() error { return s.checkMachineCalls("doer", 3) })
	sc.Step(`^the doer has been called four times$`, func() error { return s.checkMachineCalls("doer", 4) })
	sc.Step(`^the validator has not been called$`, func() error {
		if err := s.success(); err != nil {
			return err
		}
		return s.checkMachineCalls("validator", 0)
	})
	sc.Step(`^the doer has not been called$`, func() error {
		if err := s.success(); err != nil {
			return err
		}
		return s.checkMachineCalls("doer", 0)
	})
	sc.Step(`^it reports that it could not run the doer$`, func() error {
		if s.runErr == nil || !strings.Contains(string(s.output), "missing-doer") {
			return fmt.Errorf("expected a doer launch error; got %v: %s", s.runErr, s.output)
		}
		return nil
	})
	sc.Step(`^it reports that it could not read the validator's result$`, func() error {
		text := strings.ToLower(string(s.output))
		if s.runErr == nil || !strings.Contains(text, "validator") ||
			!(strings.Contains(text, "result") || strings.Contains(text, "json")) {
			return fmt.Errorf("expected an unreadable validator result; got %v: %s", s.runErr, s.output)
		}
		return nil
	})
	sc.Step(`^the factory allows at most three attempts at a task$`, func() { s.maxAttempts = 3 })
	sc.Step(`^the validator is never satisfied$`, func() { s.validatorMode = "never" })
	sc.Step(`^the validator is not satisfied the first time$`, func() { s.validatorMode = "first" })
	sc.Step(`^it reports that a task hit its limit$`, func() error {
		text := strings.ToLower(string(s.output))
		if s.runErr == nil || !(strings.Contains(text, "limit") || strings.Contains(text, "attempt")) {
			return fmt.Errorf("expected an attempt-limit failure; got %v: %s", s.runErr, s.output)
		}
		return nil
	})
	sc.Step(`^the validator's lens is (.+)$`, s.setLens)
	sc.Step(`^the validator was given "([^"]*)"$`, func(text string) error { s.lastPromptRole = "validator"; return s.promptContains("validator", text) })
	sc.Step(`^the doer was given the validator's findings$`, func() error {
		if err := s.checkMachineCalls("doer", 4); err != nil {
			return err
		}
		return s.promptContains("doer", testFinding)
	})
	sc.Step(`^the validator was given the work for the second task$`, func() error {
		if err := s.promptContains("validator", "beta.txt"); err != nil {
			return err
		}
		return s.promptContains("validator", "Implemented beta")
	})
	sc.Step(`^it was not given the work for the first task$`, func() error {
		roles := s.workRecipients
		if len(roles) == 0 {
			roles = []string{"validator"}
		}
		for _, role := range roles {
			prompt, err := s.machinePrompt(role)
			if err != nil {
				return err
			}
			if strings.Contains(prompt, "alpha.txt") || strings.Contains(prompt, "Implemented alpha") {
				return fmt.Errorf("%s was given previously committed work: %s", role, prompt)
			}
		}
		return nil
	})

	sc.Step(`^it reports that there is no seed$`, func() error { return s.reportsMissing("seed") })
	sc.Step(`^it reports that a target is required$`, func() error { return s.reportsMissing("target") })
	sc.Step(`^the factory has stopped$`, func() error {
		if !s.finished {
			return fmt.Errorf("factory did not stop before the test timeout: %s", s.output)
		}
		return nil
	})

	sc.Step(`^there is no plan$`, func() error { return absent(s.planPath()) })
	sc.Step(`^there is a plan$`, s.planExists)
	sc.Step(`^the plan is \.factory/plan\.md in the target$`, s.planExists)
	sc.Step(`^there is no plan in the factory's folder$`, func() error {
		for _, name := range []string{"plan.md", filepath.Join(".factory", "plan.md")} {
			if err := absent(filepath.Join(s.root, "factory", name)); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the plan has the tasks "([^"]*)" and "([^"]*)", and no others$`, func(first, second string) error {
		tasks, err := s.readTasks()
		if err != nil {
			return err
		}
		if len(tasks) != 2 || !((tasks[0].name == first && tasks[1].name == second) || (tasks[0].name == second && tasks[1].name == first)) {
			return fmt.Errorf("expected tasks %q and %q; got %+v", first, second, tasks)
		}
		return nil
	})
	sc.Step(`^the plan still has those three tasks$`, func() error {
		tasks, err := s.readTasks()
		if err != nil {
			return err
		}
		if len(tasks) != 3 || tasks[0].name != "alpha" || tasks[1].name != "beta" || tasks[2].name != "gamma" {
			return fmt.Errorf("expected alpha, beta and gamma; got %+v", tasks)
		}
		return nil
	})
	sc.Step(`^the plan shows every task as done$`, func() error { return s.checkAllTasks(true) })
	sc.Step(`^the plan shows every task as not done$`, func() error { return s.checkAllTasks(false) })
	sc.Step(`^the plan shows the first task as done$`, func() error { return s.checkTask(0, true) })
	sc.Step(`^the plan shows the first two tasks as done$`, func() error {
		if err := s.checkTask(0, true); err != nil {
			return err
		}
		return s.checkTask(1, true)
	})
	sc.Step(`^the plan shows the other two as not done$`, func() error {
		if err := s.checkTask(1, false); err != nil {
			return err
		}
		return s.checkTask(2, false)
	})

	sc.Step(`^there are no new commits$`, func() error {
		head, err := s.git(s.root, "rev-parse", "HEAD")
		if err != nil {
			return err
		}
		if head != s.beforeRootHead {
			return fmt.Errorf("the factory created a commit")
		}
		return nil
	})
	sc.Step(`^there are no new work commits$`, func() error { return s.checkWorkCount(0) })
	sc.Step(`^there is one new work commit$`, func() error { return s.checkWorkCount(1) })
	sc.Step(`^there are two new work commits$`, func() error { return s.checkWorkCount(2) })
	sc.Step(`^there are three new work commits$`, func() error { return s.checkWorkCount(3) })
	sc.Step(`^it contains the work for the first task$`, func() error { return s.lastWorkContains("alpha.txt") })
	sc.Step(`^it contains the work for the second task$`, func() error { return s.lastWorkContains("beta.txt") })
	sc.Step(`^its only product file is SENTINEL$`, func() error {
		files, err := s.lastWorkFiles()
		if err != nil {
			return err
		}
		if len(files) != 1 || files[0] != "SENTINEL" {
			return fmt.Errorf("expected only SENTINEL; got %v", files)
		}
		return nil
	})
	sc.Step(`^the work for alpha and beta has been committed$`, func() error {
		if err := s.success(); err != nil {
			return err
		}
		for _, name := range []string{"alpha.txt", "beta.txt"} {
			if _, err := s.git(s.target, "cat-file", "-e", "HEAD:"+s.repoPath(name)); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the committed plan matches the plan on disk$`, s.checkCommittedPlan)
	sc.Step(`^the target has no uncommitted changes$`, s.checkCleanTarget)
	sc.Step(`^the target uses the containing repository$`, func() error {
		if err := s.success(); err != nil {
			return err
		}
		repo, err := s.git(s.target, "rev-parse", "--show-toplevel")
		if err != nil {
			return err
		}
		if strings.TrimSpace(repo) != s.root {
			return fmt.Errorf("expected repository %s, got %s", s.root, repo)
		}
		return absent(filepath.Join(s.target, ".git"))
	})
	sc.Step(`^the target is a Git repository$`, func() error {
		if err := s.success(); err != nil {
			return err
		}
		repo, err := s.git(s.target, "rev-parse", "--show-toplevel")
		if err != nil {
			return err
		}
		if strings.TrimSpace(repo) != s.target {
			return fmt.Errorf("expected standalone repository %s, got %s", s.target, repo)
		}
		return nil
	})
	sc.Step(`^the factory's own files and unrelated uncommitted changes are as they were$`, func() error {
		current, err := s.protectedState()
		if err != nil {
			return err
		}
		if current != s.protected {
			return fmt.Errorf("factory files, unrelated edits, index, or history changed")
		}
		return nil
	})
	sc.Step(`^the target "([^"]*)" is unchanged$`, func(name string) error {
		before, exists := s.snapshots[name]
		if !exists {
			return fmt.Errorf("no earlier snapshot of %s", name)
		}
		after, err := s.snapshot(filepath.Join(s.root, name))
		if err != nil {
			return err
		}
		if after != before {
			return fmt.Errorf("target %s changed", name)
		}
		return nil
	})
	sc.Step(`^the targets "([^"]*)" and "([^"]*)" each have their own completed plan and committed work$`, func(first, second string) error {
		selected := s.target
		defer func() { s.target = selected }()
		for _, name := range []string{first, second} {
			s.target = filepath.Join(s.root, name)
			if err := s.checkAllTasks(true); err != nil {
				return err
			}
			if err := s.checkCommittedPlan(); err != nil {
				return err
			}
			if err := s.checkCleanTarget(); err != nil {
				return err
			}
			for _, task := range []string{"alpha.txt", "beta.txt"} {
				if _, err := s.git(s.target, "cat-file", "-e", "HEAD:"+s.repoPath(task)); err != nil {
					return err
				}
			}
		}
		return nil
	})

	sc.Step(`^the doer was pointed at the plan and at the seed$`, func() error {
		prompt, err := s.agentPrompt()
		if err != nil {
			return err
		}
		// A relative plan path is valid because the agent must run in its target.
		if !strings.Contains(prompt, filepath.Join(s.root, s.seed)) ||
			!(strings.Contains(prompt, s.planPath()) || strings.Contains(prompt, filepath.ToSlash(mustRelative(s.target, s.planPath())))) {
			return fmt.Errorf("agent arguments did not identify the resolved seed and target plan: %s", prompt)
		}
		calls, err := os.ReadFile(s.roleExecutable("doer") + ".doer.calls")
		if err != nil {
			return err
		}
		for _, cwd := range strings.Split(strings.TrimSpace(string(calls)), "\n") {
			if cwd != s.target {
				return fmt.Errorf("agent ran outside the target: %s", calls)
			}
		}
		return nil
	})
	sc.Step(`^the planner was asked for a result with the field "([^"]*)"$`, func(field string) error {
		if err := s.promptContains("planner", "JSON"); err != nil {
			return err
		}
		return s.promptContains("planner", field)
	})
	sc.Step(`^the validator was asked for a result with the fields "([^"]*)" and "([^"]*)"$`, func(first, second string) error {
		// This assertion concerns the request, even if the fixed double's
		// response lacks a newly requested field and routing subsequently fails.
		prompt, err := s.recordedPrompts("validator")
		if err != nil {
			return err
		}
		for _, field := range []string{"JSON", first, second} {
			if !strings.Contains(prompt, field) {
				return fmt.Errorf("validator request is missing field %q: %s", field, prompt)
			}
		}
		return nil
	})

	// These definitions run only when @real-agent is deliberately selected.
	sc.Step(`^the folder above the target has an AGENTS\.md saying "([^"]*)"$`, func(text string) error {
		return os.WriteFile(filepath.Join(filepath.Dir(s.target), "AGENTS.md"), []byte(text+"\n"), 0o644)
	})
	sc.Step(`^the target's CODEWORD file says "([^"]*)"$`, func(want string) error {
		if err := s.success(); err != nil {
			return err
		}
		data, err := os.ReadFile(filepath.Join(s.target, "CODEWORD"))
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(data)) != want {
			return fmt.Errorf("expected CODEWORD %q, got %q", want, data)
		}
		return nil
	})
	sc.Step(`^every machine runs pi$`, func() error { s.realAgent = true; return s.installRealHarness(false) })
	sc.Step(`^the validator's findings are about (.+)$`, s.reviewFindings)
	sc.Step(`^the doer's first attempt at a task is untestable$`, s.untestableAttempt)
	sc.Step(`^the validator has changed neither the plan nor the work$`, s.checkValidatorReadOnly)
	sc.Step(`^that task has a subtask for the finding$`, func() error {
		return s.review("Read the first validator's findings in " + s.agentExecutable() + ".validator.response.1 and the target plan. The findings must be recorded as subtasks under the task being worked on, with addressed findings marked done.")
	})
	sc.Step(`^the plan has no new task$`, func() error {
		return s.review("Compare the current plan with " + filepath.Join(s.root, "bin", "plan.before") + ". It must have the same top-level tasks; validator findings may add subtasks but no new top-level task.")
	})

	sc.Step(`^a seed describing Tetris on a board 8 columns wide, started with "([^"]*)"$`, func(command string) error {
		return s.writeSeed(fmt.Sprintf("Build terminal Tetris with a board exactly 8 columns wide. Start it with %s. Keep the display within 24 rows.\n", command))
	})
	sc.Step(`^Tetris has been built in the target$`, func() error {
		return s.review("The target contains a playable terminal Tetris game started with npm start. Launch it in a terminal to verify it works.")
	})
	sc.Step(`^"([^"]*)" in the target starts Tetris$`, func(command string) error {
		return s.review(fmt.Sprintf("Running %q in the target starts playable terminal Tetris. Launch the command in a terminal to verify it works.", command))
	})
	sc.Step(`^its board is 8 columns wide$`, func() error {
		return s.review("The actual playable Tetris board has exactly 8 columns, as shown by its implementation and terminal display.")
	})
	sc.Step(`^every task in the plan comes from the seed$`, func() error {
		return s.review("Every task in " + s.planPath() + " contributes to implementing the seed, and no task introduces unrelated requirements. Read both files.")
	})
}
