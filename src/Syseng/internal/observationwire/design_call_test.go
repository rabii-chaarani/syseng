package observationwire

import "testing"

func TestOpeningDesignWireRejectsLostFields(t *testing.T) {
	for _, raw := range []string{
		`{"problemInput":{"text":"design","supportingMaterialReferences":[null]}}`,
		`{"problemInput":{"text":"design","supportingMaterialReferences":null}}`,
		`{"problemInput":{"text":"design","text":"different"}}`,
		`{"problemInput":{"text":"\ud800"}}`,
		`{"problemInput":{"text":"design"},"draft":null}`,
		`{"problemInput":{"text":"design"},"needsInput":null}`,
		`{"problemInput":{"text":"design"},"needsInput":{"rationale":[null]}}`,
		`{"problemInput":{"text":"design"},"needsInput":{"examples":null}}`,
		`{"problemInput":{"text":"design"},"simulation":{}}`,
	} {
		if _, err := DecodeOpeningDesignCall([]byte(raw)); err == nil {
			t.Errorf("accepted unsupported or ambiguous design wire %s", raw)
		}
	}
}

func TestOpeningDesignWirePreservesReferenceOrder(t *testing.T) {
	canonical, err := DecodeOpeningDesignCall([]byte(`{"problemInput":{"text":"design","supportingMaterialReferences":["a","b"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	reversed, err := DecodeOpeningDesignCall([]byte(`{"problemInput":{"text":"design","supportingMaterialReferences":["b","a"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	first, err := DesignFingerprint(canonical)
	if err != nil {
		t.Fatal(err)
	}
	second, err := DesignFingerprint(reversed)
	if err != nil || first == second {
		t.Fatalf("reference order was lost: first=%s second=%s err=%v", first, second, err)
	}
}
