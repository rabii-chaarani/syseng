//go:build syseng_codebasegraph

package broker

import (
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	"testing"
)

func TestN1RequiresProtectedInventoryAtStartup(t *testing.T) {
	var d nativeNeedsDeployment
	w := pr.DraftWriter{Path: "/private/var/db/syseng-codebasegraph-needs/records/state.sqlite"}
	if _, err := d.resolveInventory(&managedInstallation{}, w.Anchor); err == nil {
		t.Fatal("missing protected enrollment opened the pilot")
	}
}
