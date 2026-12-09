package steps

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cucumber/godog"
)

var reviewers = []string{"reviewer_1", "reviewer_2", "reviewer_3"}

func (s *scenario) addFanMachines() error {
	for _, name := range append(append([]string{}, reviewers...), "synthesiser") {
		if err := os.CopyFS(s.machineDir(name), os.DirFS(s.machineDir("validator"))); err != nil {
			return err
		}
		if err := s.ownLogin(name); err != nil {
			return err
		}
		instructions := "Role: reviewer\nReview the supplied work. Your lens is testability. Report findings as JSON.\n"
		if name == "synthesiser" {
			instructions = "Role: synthesiser\nDecide from the supplied reports only. Return the requested boolean and findings as JSON.\n"
		}
		if err := os.WriteFile(filepath.Join(s.machineDir(name), "AGENTS.md"), []byte(instructions), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func registerFanSteps(sc *godog.ScenarioContext, s *scenario) {
	sc.Step(`^the line has the three big brains$`, s.addFanMachines)
	sc.Step(`^it reports that the branches from doer do not meet$`, func() error {
		if s.runErr == nil || !strings.Contains(string(s.output), "branches from doer do not meet") {
			return fmt.Errorf("missing branch-join error: %s", s.output)
		}
		return nil
	})
	sc.Step(`^the three big brains has replaced the validator on the "([^"]*)" line$`, func(line string) error {
		previous := s.lineName
		s.lineName = line
		defer func() { s.lineName = previous }()
		if err := s.addFanMachines(); err != nil {
			return err
		}
		for i, role := range append(append([]string{}, reviewers...), "synthesiser") {
			if err := s.configure(role, "harness", filepath.Join(s.root, "bin", "fan-agent")); err != nil {
				return err
			}
			if err := s.configure(role, "model", fmt.Sprintf("fixture-provider-%d/review-model", i+1)); err != nil {
				return err
			}
		}
		return s.writeLine(`digraph {
 start -> planner
 planner -> doer [label="not complete"]
 planner -> finish [label="complete"]
 doer -> reviewer_1
 doer -> reviewer_2
 doer -> reviewer_3
 reviewer_1 -> synthesiser
 reviewer_2 -> synthesiser
 reviewer_3 -> synthesiser
 synthesiser -> doer [label="not satisfied"]
 synthesiser -> planner [label="satisfied"]
}`)
	})
	sc.Step(`^every reviewer is always satisfied$`, func() { s.reviewerMode = "always" })
	sc.Step(`^the synthesiser is always satisfied$`, func() { s.synthMode = "always" })
	sc.Step(`^a plan with one task, not done$`, func() error {
		if err := s.preparePlan(0); err != nil {
			return err
		}
		return os.WriteFile(s.planPath(), []byte("- [ ] alpha\n"), 0o644)
	})
	sc.Step(`^every reviewer has been called once$`, func() error {
		if err := s.success(); err != nil {
			return err
		}
		for _, role := range reviewers {
			if err := s.checkMachineCalls(role, 1); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the synthesiser has been called once$`, func() error { return s.checkMachineCalls("synthesiser", 1) })
	sc.Step(`^no reviewer finishes until all three have begun$`, func() { s.fanBarrier = true })
	sc.Step(`^every reviewer was asked for a result$`, func() error {
		for _, role := range reviewers {
			if err := s.promptContains(role, "Result: a single-line JSON object"); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^every reviewer is not satisfied, with a finding of its own: "([^"]*)", "([^"]*)" or "([^"]*)"$`, func(a, b, c string) {
		s.reviewerMode = "reports"
		s.reviewerReports = []string{a, b, c}
	})
	sc.Step(`^the second reviewer is not satisfied, with the finding "([^"]*)"$`, func(report string) {
		s.reviewerMode = "second"
		s.reviewerReports = []string{"", report, ""}
	})
	sc.Step(`^the synthesiser was given "([^"]*)", "([^"]*)" and "([^"]*)"$`, func(a, b, c string) error {
		for _, report := range []string{a, b, c} {
			if err := s.promptContains("synthesiser", report); err != nil {
				return err
			}
		}
		return s.checkSynthesisInput()
	})
	sc.Step(`^the synthesiser was given "([^"]*)"$`, func(report string) error {
		if err := s.promptContains("synthesiser", report); err != nil {
			return err
		}
		return s.checkSynthesisInput()
	})
	sc.Step(`^the synthesiser is never satisfied$`, func() { s.synthMode = "never" })
	sc.Step(`^the synthesiser is not satisfied the first time$`, func() { s.synthMode = "first" })
	sc.Step(`^the doer was given the synthesiser's findings$`, func() error {
		s.lastPromptRole = "doer"
		if err := s.checkMachineCalls("doer", 2); err != nil {
			return err
		}
		return s.promptContains("doer", "Resolve the combined concern.")
	})
	sc.Step(`^the second reviewer answers in prose, with no result$`, func() { s.reviewerFault = "prose" })
	sc.Step(`^the second reviewer cannot be run$`, func() error {
		return s.configure("reviewer_2", "harness", filepath.Join(s.root, "bin", "missing-reviewer"))
	})
	sc.Step(`^it reports that it could not read reviewer_2's result$`, func() error {
		if s.runErr == nil || !strings.Contains(string(s.output), "reviewer_2") || !strings.Contains(string(s.output), "result") {
			return fmt.Errorf("missing reviewer result error: %s", s.output)
		}
		return nil
	})
	sc.Step(`^it reports that it could not run reviewer_2$`, func() error {
		if s.runErr == nil || !strings.Contains(string(s.output), "could not run reviewer_2") {
			return fmt.Errorf("missing reviewer launch error: %s", s.output)
		}
		return nil
	})
	sc.Step(`^the synthesiser has not been called$`, func() error { return s.checkMachineCalls("synthesiser", 0) })
	sc.Step(`^every reviewer was given the work for the second task$`, func() error {
		s.workRecipients = reviewers
		for _, role := range reviewers {
			if err := s.promptContains(role, "beta.txt"); err != nil {
				return err
			}
			if err := s.promptContains(role, "Implemented beta"); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^every reviewer was given the same prompt$`, func() error {
		var first string
		providers := map[string]bool{}
		for _, role := range reviewers {
			configData, err := os.ReadFile(filepath.Join(s.machineDir(role), "machine.json"))
			if err != nil {
				return err
			}
			var config map[string]string
			if err := json.Unmarshal(configData, &config); err != nil {
				return err
			}
			provider, _, ok := strings.Cut(config["model"], "/")
			if !ok || providers[provider] {
				return fmt.Errorf("reviewers must use three providers' models")
			}
			providers[provider] = true
			data, err := os.ReadFile(s.roleExecutable(role) + "." + role + ".runtime.1")
			if err != nil {
				return err
			}
			instructions, err := os.ReadFile(filepath.Join(s.machineDir(role), "AGENTS.md"))
			if err != nil {
				return err
			}
			prompt := string(data) + string(instructions)
			if first != "" && first != prompt {
				return fmt.Errorf("reviewer prompts differ")
			}
			first = prompt
		}
		return nil
	})
	sc.Step(`^the reviewers' lens is (.+)$`, func(lens string) error {
		for _, role := range reviewers {
			path := filepath.Join(s.machineDir(role), "AGENTS.md")
			if err := os.WriteFile(path, []byte("Role: reviewer\nReview only the supplied work. Your lens is "+lens+". Return JSON findings.\n"), 0o644); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^every reviewer was given "([^"]*)"$`, func(text string) error {
		for _, role := range reviewers {
			if err := s.promptContains(role, text); err != nil {
				return err
			}
		}
		return nil
	})
	sc.Step(`^the reviewers' findings are about (.+)$`, func(lens string) error {
		return s.review("Read the recorded reviewer responses in " + filepath.Join(s.root, "bin") + ". Each reviewer's findings must address " + lens + ", supported by specific observations of the current work.")
	})
}

func (s *scenario) checkSynthesisInput() error {
	s.workRecipients = []string{"synthesiser"}
	data, err := os.ReadFile(s.roleExecutable("synthesiser") + ".synthesiser.runtime.1")
	if err != nil {
		return err
	}
	for _, unwanted := range []string{"Seed:", "Plan:", "Run folder:", "Current task's work:", "alpha.txt", "Implemented alpha"} {
		if strings.Contains(string(data), unwanted) {
			return fmt.Errorf("synthesiser received %q: %s", unwanted, data)
		}
	}
	for _, role := range reviewers {
		if !strings.Contains(string(data), role) {
			return fmt.Errorf("synthesiser lacks %s's report", role)
		}
	}
	return nil
}
