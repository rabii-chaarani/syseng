package main

import (
	"encoding/json"
)

func scopedPin(value string) string {
	var record struct {
		Model    string
		Revision string `json:"model_revision"`
		Pins     struct {
			Revision string `json:"model_revision"`
		}
	}
	if json.Unmarshal([]byte(value), &record) == nil {
		for _, approved := range []string{record.Model, record.Revision, record.Pins.Revision} {
			if len(approved) == 64 {
				return approved
			}
		}
	}
	return ""
}
