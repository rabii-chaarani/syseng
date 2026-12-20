package firstneeds

import "strings"

func (s InstallSpec) hasScope() bool {
	a := s.State
	fields := []string{s.Installation, s.Caller.ProjectId, s.Caller.PrincipalId, s.Profile, a.Version, a.ProofID, a.ProofRevision, a.PolicyRevision, a.Base.Scope.SnapshotId, a.Base.ModelEntry, s.EntrySHA256}
	for _, v := range fields {
		if v == "" || strings.TrimSpace(v) != v {
			return false
		}
	}
	return true
}
