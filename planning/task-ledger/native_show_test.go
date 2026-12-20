package main

import (
	"testing"

	"github.com/rabii-chaarani/syseng/planning/internal/acceptance"
)

func TestCompletedNativeModel(t *testing.T) {
	n, _ := acceptance.Native("DesktopDeployment.UC01.VM.P6")
	b := acceptance.Resolve(n.Model, n.Task, []string{"MacOSManagedFirstNeeds"}, nil)
	var task taskView
	task.State = "completed"
	task.ModelRevision = "global"
	task.presentAcceptance(&b)
	if task.ModelRevision != n.Model {
		t.Fatal("lost model pin on completion")
	}
	b.Gap = "unverified historical evidence"
	task.ModelRevision = "global"
	task.presentAcceptance(&b)
	if task.ModelRevision != "global" {
		t.Fatal("reinterpreted unverified history")
	}
}
