package main

import "testing"

func TestNativeScopeDrift(t *testing.T) {
	for name, change := range map[string]string{
		"Red record missing":          "DELETE FROM metadata WHERE name='amendment.DesktopDeployment.UC01.VM.P5.red.R2'",
		"Red scope changed":           "UPDATE metadata SET value=json_set(value,'$.scope_sha256','wrong') WHERE name='amendment.DesktopDeployment.UC01.VM.P5.red.R2'",
		"new amendment":               "INSERT INTO metadata VALUES('amendment.DesktopDeployment.UC01.VM.P5.R3','{}')",
		"native substitution missing": "DELETE FROM metadata WHERE name='amendment.DesktopDeployment.UC01.NativeMac.R1'",
		"different owner":             "UPDATE tasks SET work_item='Other' WHERE serial_order=388",
		"changed outcome":             "UPDATE tasks SET outcome='Other' WHERE serial_order=387",
		"missing Red edge":            "DELETE FROM prerequisites WHERE task_id='DesktopDeployment.UC01.VM.P5'",
	} {
		t.Run(name, func(t *testing.T) {
			tx, s := nativeScopeFixture(t)
			_, err := tx.Exec(change)
			requireSubtaskSuccess(t, err)
			for _, id := range []string{"DesktopDeployment.UC01.VM.P5", "DesktopDeployment.UC01.VM.P5.red"} {
				b, err := acceptanceFor(tx, s, id)
				requireSubtaskSuccess(t, err)
				if b.Gap == "" || b.ID != "" {
					t.Fatal("admitted changed native pair", id)
				}
			}
		})
	}
}
