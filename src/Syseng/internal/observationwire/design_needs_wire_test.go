package observationwire

import "testing"

func TestOpeningDesignWireBindsCompleteInterviewAnswers(t *testing.T) {
	const original = `{"problemInput":{"text":"design"},"needsInput":{"problemContext":"facility","affectedStakeholders":["operator"],"desiredOutcomes":["detect flow","warn operator"],"rationale":["avoid outages","reduce delay"]}}`
	const changed = `{"problemInput":{"text":"design"},"needsInput":{"problemContext":"facility","affectedStakeholders":["operator"],"desiredOutcomes":["warn operator","detect flow"],"rationale":["avoid outages","reduce delay"]}}`
	first, err := DecodeOpeningDesignCall([]byte(original))
	if err != nil {
		t.Fatal(err)
	}
	second, err := DecodeOpeningDesignCall([]byte(changed))
	if err != nil {
		t.Fatal(err)
	}
	firstFingerprint, err := DesignFingerprint(first)
	if err != nil {
		t.Fatal(err)
	}
	secondFingerprint, err := DesignFingerprint(second)
	if err != nil || firstFingerprint == secondFingerprint {
		t.Fatalf("order change did not change the interview fingerprint: %v", err)
	}
}
