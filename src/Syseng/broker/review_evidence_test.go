package broker

import "testing"

func TestMilestone5OwnerEnrollment(t *testing.T) {
	for _, uc := range []string{"UC06", "UC07", "UC09", "UC11", "UC12", "UC13", "UC14"} {
		t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "")
		if ReviewEvidenceOwner(uc) != nil {
			t.Fatal("disabled", uc)
		}
		t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
		if ReviewEvidenceOwner(uc) == nil {
			t.Fatal("missing", uc)
		}
	}
	if ReviewEvidenceOwner("UC05") != nil {
		t.Fatal("unexpected route")
	}
}
