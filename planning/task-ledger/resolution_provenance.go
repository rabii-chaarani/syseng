package main

import "encoding/hex"

func (r resolutionBinding) validProvenance() bool {
	for _, v := range []string{r.Identity, r.Plan} {
		if !resolutionDigest(v, 32) {
			return false
		}
	}
	return r.Status != "" && resolutionDigest(r.Candidate, 20)
}
func resolutionDigest(value string, n int) bool {
	b, err := hex.DecodeString(value)
	return err == nil && len(b) == n
}
