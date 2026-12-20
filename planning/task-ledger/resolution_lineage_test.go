package main

import "strings"

func (f *approvalFixture) setup(parent, schedule, first, sibling string) {
	exec := f.exec
	exec("CREATE TABLE metadata(name TEXT PRIMARY KEY,value TEXT NOT NULL)")
	exec("CREATE TABLE plan_nodes(id TEXT PRIMARY KEY,parent TEXT,kind TEXT,identity TEXT,active INTEGER)")
	for _, n := range [][3]string{{schedule, parent, "resolution"}, {first, schedule, "blocker"}, {sibling, parent, "resolution"}} {
		exec("INSERT INTO plan_nodes VALUES(?,?,?,?,1)", n[0], n[1], n[2], fingerprint([]byte(n[0])))
	}

	f.old = strings.Repeat("a", 64)
	f.snap = snapshot{Approved: map[string]string{"revision": f.old}}
	exec("INSERT INTO metadata VALUES(?,?)", "amendment.UC01.workingDraftSource.R4", f.encode(map[string]string{"model_revision": f.old}))
}

func (f *approvalFixture) exec(q string, args ...any) {
	f.Helper()
	_, err := f.tx.Exec(q, args...)
	requireSubtaskSuccess(f.T, err)
}
