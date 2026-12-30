//go:build syseng_codebasegraph

package broker

import (
	"bytes"
	"encoding/json"
	adapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
)

// Only the protected deployment can supply these inputs. The rule anchor
// comes from the installed broker, independently of the public package.
type initialNeedsInventory struct {
	consent          pr.CodebaseGraphConsent
	bundle, reviewed []byte
}

func (d nativeNeedsDeployment) resolveInventory(m *managedInstallation, anchor pr.DraftRuleAnchor) (adapter.NeedsInventory, error) {
	var inv adapter.NeedsInventory
	if m == nil || pr.CheckCodebaseGraphLocation(m.spec) != nil {
		return inv, errNeedsUnavailable
	}
	raw := bytes.Clone(d.inventory.reviewed)
	c := d.inventory.consent
	c.EngineerKey = bytes.Clone(c.EngineerKey)
	if c.VerifyPackage(anchor, bytes.Clone(d.inventory.bundle), raw) != nil || json.Unmarshal(raw, &inv) != nil || inv.TransitionDigest != "" {
		return adapter.NeedsInventory{}, errNeedsUnavailable
	}
	inv.TransitionDigest = anchor.TransitionDigest
	return inv, nil
}
