package steps

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/cucumber/godog"
)

func registerWatchingSteps(sc *godog.ScenarioContext, s *scenario) {
	sc.Step(`^I watch the "([^"]*)" run$`, func(name string) error {
		if err := s.selectRun(name); err != nil {
			return err
		}
		cmd := exec.Command(s.root+"/factory/factory", "watch", name, "--target", s.target)
		cmd.Dir = s.root
		output, err := cmd.CombinedOutput()
		s.watched = string(output)
		if err != nil {
			return fmt.Errorf("watch: %w: %s; run: %v %s", err, output, s.runErr, s.output)
		}
		return nil
	})
	sc.Step(`^it shows tokens in and tokens out for the (doer|validator)$`, func(role string) error {
		if !strings.Contains(s.watched, "tokens "+role+" 100 in / 20 out") {
			return fmt.Errorf("missing exact ACP usage for %s: %s", role, s.watched)
		}
		return nil
	})
}
