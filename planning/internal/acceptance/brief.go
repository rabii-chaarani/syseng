// Package acceptance resolves only scopes backed by the reviewed model export.
package acceptance

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"

	"slices"
	"strings"
)

//go:generate python3 generate.py
//go:embed catalog.json
var catalog []byte

type Criterion struct {
	Disposition  string        `json:"disposition,omitempty"`
	Sources      []ModelSource `json:"sources,omitempty"`
	Checks       []string      `json:"checks,omitempty"`
	Case         string        `json:"case,omitempty"`
	Source       string        `json:"source"`
	Requirements []string      `json:"requirements,omitempty"`
	Condition    string        `json:"condition"`
	Expected     string        `json:"expected"`
}
type Brief struct {
	Scope    string      `json:"scope"`
	Model    string      `json:"model"`
	Behavior string      `json:"behavior"`
	Criteria []Criterion `json:"criteria"`
	Artifact string      `json:"artifact,omitempty"`
	ID       string      `json:"id,omitempty"`
	Gap      string      `json:"gap,omitempty"`
}
type exchange struct {
	Conjugated      bool
	Contract        string
	Inputs, Outputs []string
}

var approved struct {
	Workflows map[string]string
	Model     string
	Cases     map[string]struct {
		Owner, Behavior string
		Criterion
	}
	Ports       map[string]exchange
	Connections map[string][]string
}

func init() {
	if err := json.Unmarshal(catalog, &approved); err != nil {
		panic(err)
	}
}

// Revision binds audit previews to the exact approved catalog in the binary.
func Revision() string {
	outcomes, _ := json.Marshal([]any{lifecycleOutcomes, nativeDigest})
	return fmt.Sprintf("%x", sha256.Sum256(append(slices.Clone(catalog), outcomes...)))
}

func Resolve(pin, scope string, model, cases []string) Brief {
	b := Brief{Scope: scope, Model: pin}
	n, scoped := Native(scope)
	switch {
	case scoped:
		b.fromNative(n, model, cases)
	case pin != approved.Model:
		b.Gap = "no approved acceptance sources for this model revision"
	case len(cases) > 0:
		b.fromCases(cases, model)
	default:
		b.fromExchange(model)
	}
	if b.Gap == "" && (strings.TrimSpace(b.Behavior) == "" || len(b.Criteria) == 0) {
		b.Gap = "missing approved behaviour or acceptance criteria"
	}
	if b.Gap != "" {
		b.Behavior = ""
		b.Criteria = nil
		return b
	}
	data, _ := json.Marshal(b)
	b.Artifact = string(data)
	b.ID = fmt.Sprintf("%x", sha256.Sum256(data))
	return b
}
