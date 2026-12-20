package acceptance

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// The reviewed crosswalk is a closed set. A new disposition needs a new review.
//
//go:embed native.json
var nativeJSON []byte

const nativeDigest = "5a9775fb77f387d3d76b4bcff16fff980e9c26beea966c0d9e1adc79ae9bf9bc"

type ModelSource struct {
	Path     string `json:"path"`
	Name     string `json:"qualified_name"`
	SHA256   string `json:"sha256"`
	Stage    int    `json:"stage"`
	Approval string `json:"approval_ref"`
}

type NativeBinding struct {
	Task     string
	Model    string `json:"model_revision"`
	Behavior string
	Criteria []struct {
		ID, Condition, Expected, Disposition string
		State                                string `json:"resulting_state"`
		Sources                              []ModelSource
		Checks                               []string
	}
}

var native []NativeBinding

func init() {
	if fmt.Sprintf("%x", sha256.Sum256(nativeJSON)) != nativeDigest {
		panic("unreviewed native acceptance inventory")
	}
	if err := json.Unmarshal(nativeJSON, &native); err != nil {
		panic(err)
	}
}

func Native(scope string) (NativeBinding, bool) {
	for _, b := range native {
		if scope == b.Task {
			return b, true
		}
	}
	return NativeBinding{}, false
}

func (b *Brief) fromNative(n NativeBinding, model, cases []string) {
	if b.Model != n.Model || !slices.Equal(model, []string{"MacOSManagedFirstNeeds"}) || len(cases) != 0 {
		b.Gap = "native model revision or task trace differs from the reviewed scope"
		return
	}
	b.Behavior = n.Behavior
	var gaps []string
	for _, item := range n.Criteria {
		switch item.Disposition {
		case "MODEL", "QUALIFICATION":
			b.Criteria = append(b.Criteria, Criterion{
				Source: item.ID, Disposition: item.Disposition, Sources: item.Sources, Checks: item.Checks,
				Condition: item.Condition, Expected: item.Expected + " " + item.State,
			})
		default:
			gaps = append(gaps, item.ID+" — "+item.Expected)
		}
	}
	if len(gaps) > 0 {
		b.Gap = "missing approved model coverage for " + strings.Join(gaps, " / ")
	}
}
