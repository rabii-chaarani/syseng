package main

import "encoding/json"

// greenRecord retains the source task metadata and depends on its new Red.
func greenRecord(base *taskRecord, redName, outcome string, tests []json.RawMessage) (*taskRecord, error) {
	green := cloneTask(base)
	for name, value := range map[string]any{
		"phase": "green", "prerequisites": []string{redName},
		"verificationTests": tests,
		"outcome":           outcome + " Run the same Red tests again and record passing results.",
	} {
		if err := setTaskField(green, name, value); err != nil {
			return nil, err
		}
	}
	return green, nil
}
