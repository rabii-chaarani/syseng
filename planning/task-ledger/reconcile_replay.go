package main

import (
	"encoding/json"
	"fmt"
)

func verifyReplay(prior, redReplay string) error {
	if json.Valid([]byte(prior)) {
		return fmt.Errorf("cannot replace a recorded Red receipt")
	}
	var replay struct {
		Red struct {
			Run struct {
				SHA string `json:"sha256"`
			}
		}
	}
	if err := json.Unmarshal([]byte(redReplay), &replay); err != nil {
		return err
	}
	if replay.Red.Run.SHA != fingerprint([]byte(prior)) {
		return fmt.Errorf("historical Red receipt must bind the exact original evidence text as its run artifact")
	}
	return nil
}
