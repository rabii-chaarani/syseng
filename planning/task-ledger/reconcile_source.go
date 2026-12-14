package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// Accept only the ledger baseline or an approval recorded for this particular
// slice. A matching digest somewhere in another task's evidence is insufficient.
func acceptsModel(tx *sql.Tx, id, model string, s snapshot) bool {
	var original string
	err := tx.QueryRow(`WITH RECURSIVE lineage(id) AS (VALUES(?) UNION SELECT parent FROM plan_nodes JOIN lineage ON plan_nodes.id=lineage.id)
 SELECT id FROM lineage WHERE id NOT IN (SELECT id FROM plan_nodes)`, id).Scan(&original)
	if err != nil {
		return false
	}
	id = strings.TrimSuffix(original, ".red")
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
	rows, err := tx.Query("SELECT name,value FROM metadata WHERE name LIKE 'amendment.%' ORDER BY name DESC")
	if err != nil {
		return false
	}
	defer rows.Close()
	for rows.Next() {
		var key, value string
		if rows.Scan(&key, &value) != nil {
			return false
		}
		if !strings.HasPrefix(key, "amendment."+prefix+".") {
			continue
		}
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
					return model == approved
				}
			}
		}
	}
	return rows.Err() == nil && model == s.Approved["revision"]
}

func verifyTaskSource(s snapshot, proof proofHeader) error {
	// A local uncommitted snapshot has a content identity. A Git receipt can
	// instead name an immutable commit from any linked checkout.
	if proof.Source.Revision == hashValue(s.Files) && proof.Source.Tree == proof.Source.Revision {
		if proof.Model.SHA256 != s.Model {
			return fmt.Errorf("local receipt needs the exact approved checkout model")
		}
		return nil
	}
	tree, err := exec.Command("git", "-C", s.Root, "ls-tree", "-rz", "--full-tree", proof.Source.Revision).Output()
	if err != nil || fingerprint(tree) != proof.Source.Tree {
		return fmt.Errorf("receipt does not match a current snapshot or its pinned Git tree")
	}
	return verifyCommitModel(s.Root, proof.Source.Revision, proof.Model.SHA256)
}
