package sourcepublication

import (
	"strings"
	"testing"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestManagedDraftDisplay(t *testing.T) {
	const rule = "name-resolution/name-conflict"
	ids := []string{"Pump__Motor", "Pump___401"}
	text, ok := NameConflict(rule, ids)
	if !ok || text != rule+" affects Pump__Motor, Pump___401" {
		t.Fatal("wrong conflict display")
	}
	r := api.DesignReply{Outcome: api.UC01OutcomeFailed, Reason: text}
	if _, _, err := ForManagedDraft("call", r); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ForDesignReply("call", r); err == nil {
		t.Fatal("ordinary publication admitted a failure")
	}
	for _, s := range []string{"/private/file:1:3", "raw diagnostic", "X, Y", "X\nconfidential", ""} {
		if _, ok := NameConflict(rule, []string{"A", s}); ok {
			t.Fatal("unsafe element")
		}
		r.Reason = strings.Replace(text, "Pump___401", s, 1)
		if s != "X, Y" {
			if _, _, err := ForManagedDraft("call", r); err == nil {
				t.Fatal("unsafe display")
			}
		}
	}
}
