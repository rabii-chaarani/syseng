// Test both a legitimate pre-existing claim and an artificial SQLite
// fault after the first platform insert. Neither case can leave a
// partial pair installed. After a successful retry, corrupt a stored
// definition in the fixture and verify that the digest check rejects it.
// The original task graph and history remain the reference for recovery.

package ledger_test

func checkRollback(f *fixture) {
	f.run("claim", "WindowsX64.verify", "--agent", "another")
	f.reject("pending", "add-native-receipt-checks")
	f.reject("Unknown task", "show", macReceipt)
	f.run("release", "WindowsX64.verify", "--agent", "another")
	f.exec(`CREATE TRIGGER abort_windows BEFORE INSERT ON tasks WHEN new.id='WindowsX64.UC02SaveReceipts.verify'
	BEGIN SELECT RAISE(ABORT, 'injected failure'); END`)
	f.reject("injected failure", "add-native-receipt-checks")
	f.reject("Unknown task", "show", macReceipt)
	f.exec("DROP TRIGGER abort_windows")
	f.run("add-native-receipt-checks")
	f.exec("UPDATE tasks SET label='conflicting definition' WHERE id=?", windowsReceipt)
	f.reject("conflict", "add-native-receipt-checks")
}
