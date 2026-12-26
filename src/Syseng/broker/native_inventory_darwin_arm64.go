//go:build !syseng_codebasegraph

package broker

import (
	adapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

type initialNeedsInventory = adapter.NeedsInventory

func (d nativeNeedsDeployment) resolveInventory(_ *managedInstallation, _ pr.DraftRuleAnchor) (adapter.NeedsInventory, error) {
	return d.inventory, nil
}
