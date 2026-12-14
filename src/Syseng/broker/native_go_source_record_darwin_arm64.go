//go:build darwin && arm64

package broker

import (
	"encoding/json"
	"os"
)

func recordNativeSourceWrite(writer *nativeSourceWriter) {
	disposition := "not attempted"
	if writer.attempted {
		disposition = "unconfirmed"
	}
	if writer.confirmed {
		disposition = "confirmed"
	}
	_ = json.NewEncoder(os.Stderr).Encode(map[string]string{
		"sysengNativeWrite": disposition,
		"invocationId":      writer.invocationID,
		"attemptId":         writer.attemptID,
		"admittedRevision":  writer.publication.AdmittedRevision,
		"currentRevision":   writer.publication.CurrentRevision,
	})
}

func recordNativeSourcePeer(role string, pid int) {
	_ = json.NewEncoder(os.Stderr).Encode(map[string]any{
		"sysengNativeRole": role,
		"peerPid":          pid,
	})
}
