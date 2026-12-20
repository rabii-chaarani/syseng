package modelvalue_test

import (
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type receiptDisposition string

type receiptEvidence interface {
	ModelType() string
}

type enumReceipt struct {
	Optional receiptDisposition `json:"optional,omitempty"`
	Required receiptDisposition `json:"required"`
	Evidence receiptEvidence    `json:"evidence,omitempty"`
}

func (enumReceipt) ModelType() string { return "Fixture::Receipt" }

func TestOptionalEnumRecord(t *testing.T) {
	for _, test := range []struct {
		name string
		set  bool
		slot modelvalue.Value
		want receiptDisposition
	}{
		{name: "missing slot"},
		{name: "nil slot", set: true},
		{name: "empty sequence", set: true, slot: modelvalue.Sequence{}},
		{name: "literal", set: true, slot: "committed", want: "committed"},
		{name: "singleton", set: true, slot: modelvalue.Sequence{"committed"}, want: "committed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := modelvalue.Slots{"required": "retained"}
			if test.set {
				input["optional"] = test.slot
			}
			record := modelvalue.Record{Type: enumReceipt{}.ModelType(), Fields: input}
			got, err := modelvalue.ToGo[enumReceipt](record, nil)
			if err != nil || got.Optional != test.want || got.Required != "retained" || got.Evidence != nil {
				t.Fatalf("decode got %#v, %v", got, err)
			}
			output, err := modelvalue.FromGo(got)
			encoded, isRecord := output.(modelvalue.Record)
			value, hasSlot := encoded.Fields["optional"]
			var want modelvalue.Value
			if test.want != "" {
				want = string(test.want)
			}
			if err != nil || !isRecord || !hasSlot || value != want || encoded.Fields["required"] != "retained" {
				t.Fatalf("encode got %#v, %v", output, err)
			}
		})
	}
}

func TestEnumRecordRejectsInvalidValues(t *testing.T) {
	for _, fields := range []modelvalue.Slots{
		{},
		{"required": "retained", "optional": int64(1)},
		{"required": "retained", "optional": modelvalue.Sequence{"first", "second"}},
	} {
		record := modelvalue.Record{Type: enumReceipt{}.ModelType(), Fields: fields}
		if _, err := modelvalue.ToGo[enumReceipt](record, nil); err == nil {
			t.Errorf("accepted invalid record %#v", fields)
		}
	}
	if _, err := modelvalue.ToGo[receiptDisposition](nil, nil); err == nil {
		t.Error("accepted absent required enum outside a record")
	}
}
