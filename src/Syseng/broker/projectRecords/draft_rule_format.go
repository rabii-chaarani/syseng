package projectRecords

import "errors"

type installedDraftRule struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	SelectorKind string `json:"selectorKind"`
	Selector     string `json:"selector"`
	Prohibition  string `json:"prohibition,omitempty"`
}

func verifyDraftRules(data []byte) error {
	rules, err := canonicalDraftRuleJSON[[]installedDraftRule](data)
	if err != nil {
		return err
	}
	if rules == nil {
		return errors.New("draft rules must be an ordered JSON array")
	}
	byID := make(map[string]installedDraftRule, len(rules))
	for _, rule := range rules {
		if err := checkInstalledDraftRule(rule); err != nil {
			return err
		}
		if _, exists := byID[rule.ID]; exists {
			return errors.New("duplicate draft rule ID")
		}
		byID[rule.ID] = rule
	}
	for _, rule := range rules {
		if rule.Kind != "exception" {
			continue
		}
		target := byID[rule.Prohibition]
		if target.Kind != "prohibit" || target.SelectorKind != rule.SelectorKind || target.Selector != rule.Selector {
			return errors.New("draft rule exception must identify a prohibition with the same selector")
		}
	}
	return nil
}

func checkInstalledDraftRule(rule installedDraftRule) error {
	if !validDraftIdentity(rule.ID) || !validDraftIdentity(rule.Selector) ||
		(rule.SelectorKind != "element" && rule.SelectorKind != "pattern") {
		return errors.New("invalid draft rule identity or selector")
	}
	switch rule.Kind {
	case "allow", "prohibit":
		if rule.Prohibition != "" {
			return errors.New("only a draft rule exception may identify a prohibition")
		}
	case "exception":
		if !validDraftIdentity(rule.Prohibition) {
			return errors.New("draft rule exception has no prohibition")
		}
	default:
		return errors.New("unsupported draft rule kind")
	}
	return nil
}
