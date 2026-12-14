// Test both a legitimate pre-existing claim and an artificial SQLite
// fault after the first platform insert. Neither case can leave a
// partial pair installed. After a successful retry, corrupt a stored
// definition in the fixture and verify that the digest check rejects it.
// The original task graph and history remain the reference for recovery.

package ledger_test

func checkRollback(f *fixture) {
	runFixture(f, "claim", "WindowsX64.verify", "--agent", "another")
	rejectFixture(f, "pending", "add-native-receipt-checks")
	rejectFixture(f, "Unknown task", "show", macReceipt)
	runFixture(f, "release", "WindowsX64.verify", "--agent", "another")
	execFixture(f, `CREATE TRIGGER abort_windows BEFORE INSERT ON tasks WHEN new.id='WindowsX64.UC02SaveReceipts.verify'
	BEGIN SELECT RAISE(ABORT, 'injected failure'); END`)
	rejectFixture(f, "injected failure", "add-native-receipt-checks")
	rejectFixture(f, "Unknown task", "show", macReceipt)
	execFixture(f, "DROP TRIGGER abort_windows")
	runFixture(f, "add-native-receipt-checks")
	execFixture(f, "UPDATE tasks SET label='conflicting definition' WHERE id=?", windowsReceipt)
	rejectFixture(f, "conflict", "add-native-receipt-checks")
}
