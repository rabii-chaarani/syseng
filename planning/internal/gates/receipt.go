package gates

import "fmt"

const schemaVersion = 1

type receipt struct {
	SchemaVersion int           `json:"schema_version"`
	Phase         string        `json:"phase"`
	Scope         scope         `json:"scope"`
	Source        sourcePin     `json:"source"`
	Model         modelPin      `json:"model"`
	Red           *redProof     `json:"red,omitempty"`
	Green         *greenProof   `json:"green,omitempty"`
	Verification  *verification `json:"verification,omitempty"`
	Resolution    *resolution   `json:"resolution,omitempty"`
	Draft         *draft        `json:"draft,omitempty"`
	Merge         *merge        `json:"merge,omitempty"`
	Release       *release      `json:"release,omitempty"`
}

type scope struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

type sourcePin struct {
	Revision   string `json:"revision"`
	TreeSHA256 string `json:"tree_sha256"`
}

type modelPin struct {
	Revision string `json:"revision"`
	SHA256   string `json:"sha256"`
	Approved bool   `json:"approved"`
}

func validateReceiptBody(value *receipt, phase, scopeKind string) error {
	if value.SchemaVersion != schemaVersion {
		return fmt.Errorf("unsupported evidence schema version %d", value.SchemaVersion)
	}
	if err := validateScope(value.Scope, phase, scopeKind); err != nil {
		return err
	}
	if err := validatePins(value, phase); err != nil {
		return err
	}
	return validateSingleProof(value, phase)
}

func validateScope(value scope, phase, kind string) error {
	if value.ID == "" {
		return fmt.Errorf("%s evidence requires a task or stage scope id", phase)
	}
	switch value.Kind {
	case "task", "stage":
	default:
		return fmt.Errorf("%s evidence scope kind must be task or stage", phase)
	}
	if kind != "" && value.Kind != kind {
		return fmt.Errorf("%s evidence must be scoped to a %s", phase, kind)
	}
	return nil
}
