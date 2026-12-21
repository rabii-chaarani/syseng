package contracts

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"

	"github.com/rabii-chaarani/syseng/src/Syseng/internal/contractbase"
)

func PlanningAdmissionEnabled() bool {
	return os.Getenv("SYSENG_ENABLE_PLAN_START") == "1" && PlanningSaveReceiptsEnabled()
}

func PlanningInputIdentity(input any) (string, error) {
	raw, err := json.Marshal(input)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw)), nil
}

func PlanningRecordIdentity(caller contractbase.AuthenticatedCaller, pin *string, record RequestEvidence) (string, error) {
	if record.Plan != nil {
		return PlanningSavePayloadIdentity(caller, pin, record)
	}
	return PlanningInputIdentity([]any{caller, pin, record})
}

func PlanningCallerRole(role contractbase.CallerRole) bool {
	return role == contractbase.CallerRoleEngineer || PlanningAdmissionEnabled() && role == contractbase.CallerRoleAgent
}
