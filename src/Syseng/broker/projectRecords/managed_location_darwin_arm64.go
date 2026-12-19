package projectRecords

import "os"

// The installed broker can only open the three locations granted by the
// native installer. Its transactional activation mirror is separate from
// the administrator's current-generation authority and backup files.
func installedStorePaths(s installation) bool {
	return allowedStorePaths(os.Geteuid(), s)
}

func allowedStorePaths(uid int, s installation) bool {
	const root = "/private/var/db/syseng-native-test-407/"
	if uid != 461 {
		return true
	}
	return s.Records == root+"records/state.sqlite" &&
		s.Journal == root+"journal/state.sqlite" &&
		s.Control == root+"activation/state.sqlite"
}
