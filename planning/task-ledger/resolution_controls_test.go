package main

import "strings"

func (f *approvalFixture) verifyGrant() (string, string) {
	check, exec, receipt := f.check, f.exec, f.receipt
	old, current, marker, key, hold := f.old, f.current, f.marker, f.key, f.hold
	check("inherited", old, true)
	exec("INSERT INTO metadata VALUES(?,?)", marker, hold)
	check("missing grant", old, false)
	check("unapproved new model", current, false)
	evidence := receipt(current)
	grant := fingerprint([]byte("managedVM.R2\x00" + hold + "\x00" + evidence))
	exec("INSERT INTO metadata VALUES(?,?)", key, grant)
	check("qualified", current, true)
	check("old model", old, false)
	return evidence, grant
}
func (f *approvalFixture) verifyFailures(evidence, grant string) {
	t, tx, task, snap := f.T, f.tx, f.task, f.snap
	rev, tree, exec, check := f.rev, f.tree, f.exec, f.check
	id, identity, current, old, key, marker := f.id, f.identity, f.current, f.old, f.key, f.marker
	for _, bad := range []string{strings.Replace(evidence, rev, strings.Repeat("e", 40), -1), strings.Replace(evidence, tree, strings.Repeat("f", 64), 1), strings.Replace(evidence, "verified version", "unreviewed claim", 1)} {
		if checkReceipt(tx, task, "resolution", bad, "", snap) == nil {
			t.Fatal("changed receipt")
		}
	}
	exec("UPDATE plan_nodes SET active=0 WHERE id=?", id)
	check("inactive", current, false)
	exec("UPDATE plan_nodes SET active=1,identity='changed' WHERE id=?", id)
	check("changed identity", current, false)
	exec("UPDATE plan_nodes SET identity=? WHERE id=?", identity, id)
	exec("UPDATE metadata SET value='bad' WHERE name=?", key)
	check("malformed", old, false)
	exec("UPDATE metadata SET value=? WHERE name=?", grant, key)
	exec("UPDATE metadata SET value='{}' WHERE name=?", marker)
	check("bad hold", old, false)
	exec("DELETE FROM metadata WHERE name=?", marker)
	check("orphan", old, false)
}
