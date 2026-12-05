package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func unresolvedScenarioRefusal(key string, ambiguous bool) contracts.ScenarioPreparation {
	reason := "no scenario " + key
	if key == "" {
		reason = "scenario key is required"
	} else if ambiguous {
		reason = "scenario key is ambiguous: " + key
	}
	return scenarioRefusal(contracts.ScenarioPreparationOutcomeUnresolvedScenario, reason, "")
}

func scenarioRefusal(outcome contracts.ScenarioPreparationOutcome, reason, scenario string) contracts.ScenarioPreparation {
	preparation := contracts.ScenarioPreparation{Outcome: outcome, Reason: &reason}
	if scenario != "" {
		preparation.ResolvedScenario = &scenario
	}
	return preparation
}
