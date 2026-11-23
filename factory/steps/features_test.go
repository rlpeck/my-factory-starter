package steps

import (
	"flag"
	"testing"

	"github.com/cucumber/godog"
)

var tags = flag.String("tags", "~@real-agent", "Gherkin tag expression")
var featurePath = flag.String("features", "../spec/features", "feature folder or file:line")

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		Name:                "factory",
		ScenarioInitializer: InitializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{*featurePath},
			Tags:     *tags,
			Strict:   true,
			NoColors: true,
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("feature suite did not pass")
	}
}

func InitializeScenario(sc *godog.ScenarioContext) {
	// Register step definitions here as we work through each example.
}
