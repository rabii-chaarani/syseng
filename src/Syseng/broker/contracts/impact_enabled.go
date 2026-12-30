package contracts

import "os"

func ImpactEvidenceEnabled() bool {
	return os.Getenv("SYSENG_ENABLE_UC12_EVIDENCE") == "1"
}
