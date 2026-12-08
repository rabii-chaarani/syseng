//go:build darwin && arm64

package main

import (
	"encoding/json"
	"io"
	"sync"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type observationReportWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func writeObservationReport(writer *observationReportWriter, report contracts.AttemptReport) error {
	writer.mu.Lock()
	defer writer.mu.Unlock()
	return json.NewEncoder(writer.w).Encode(struct {
		Observation contracts.AttemptReport `json:"sysengObservation"`
	}{report})
}
