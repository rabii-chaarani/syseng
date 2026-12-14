package main

import (
	"strings"
)

func approvalKey(id string) string {
	prefix := id
	switch id {
	case "DesignControl.UC01.workingDraftSource", "LocalBroker.UC01.nativeDesignRoute":
		_, prefix, _ = strings.Cut(id, ".")
	case "ArtifactGeneration.UC05", "Syseng.UC05.nativeGo":
		prefix = "UC05.NativeGo"
	case "ArtifactGeneration.UC05.publishReply":
		prefix = "UC05.OwnerPublication"
	case "OperationGateway.UC05.publishReply":
		prefix = "UC05.GatewayRelease"
	case "ProjectRecords.UC05.liveAttemptPolicy":
		prefix = "UC05.LiveAttemptPolicy"
	}
	return prefix
}
