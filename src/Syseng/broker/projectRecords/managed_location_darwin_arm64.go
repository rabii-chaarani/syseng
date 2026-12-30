package projectRecords

import "os"

// The installed broker can only open the three locations granted by the
// native installer. Its transactional activation mirror is separate from
// the administrator's current-generation authority and backup files.
func installedStorePaths(s installation) bool {
	return allowedStorePaths(os.Geteuid(), s)
}

func allowedStorePaths(uid int, s installation) bool {
	// This legacy entry has no independently current enrollment anchor.
	// The pilot registration is never sufficient authority to open or seed it.
	if codebaseGraphBuild {
		return false
	}
	if uid != 461 {
		return !reservedManagedStore(s.Records) && !reservedManagedStore(s.Journal) && !reservedManagedStore(s.Control)
	}
	const root = "/private/var/db/syseng-native-test-407/"
	return s.Records == root+"records/state.sqlite" &&
		s.Journal == root+"journal/state.sqlite" &&
		s.Control == root+"activation/state.sqlite"
}
