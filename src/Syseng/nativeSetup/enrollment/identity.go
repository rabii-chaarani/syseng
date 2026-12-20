//go:build syseng_enrollment

package enrollment

func (r Roster) rolesValid(corroborated bool) bool {
	for i, id := range r.Roles {
		if id.PID < 2 || id.Version == 0 || (id.Born != 0) != corroborated || id.CDHash == [20]byte{} {
			return false
		}
		for _, previous := range r.Roles[:i] {
			if id.PID == previous.PID || id.CDHash == previous.CDHash {
				return false
			}
		}
	}
	return true
}
