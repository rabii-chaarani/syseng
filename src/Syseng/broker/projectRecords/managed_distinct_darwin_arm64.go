package projectRecords

import "os"

// Case and Unicode aliases can spell the same APFS directory differently.
// Keep the physical parent identities for this single validation pass.
type managedParents []os.FileInfo

func (p *managedParents) add(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	for _, seen := range *p {
		if os.SameFile(info, seen) {
			return errInstallation
		}
	}
	*p = append(*p, info)
	return nil
}
