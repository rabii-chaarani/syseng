//go:build darwin && arm64

package broker

import (
	"errors"
	"time"

	projectrecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	repositoryadapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// NativeGoSourceConfig is the trusted deployment input for one native session.
type NativeGoSourceConfig struct {
	Enabled           bool
	Caller            contracts.AuthenticatedCaller
	ProfileID         string
	SessionID         string
	ObservationSocket string
	DispatchSocket    string
	RecordsPath       string
	ScratchParent     string
	GitExecutable     string
	SysMLExecutable   string
	HostPID           int
	AdapterPID        int
	UID               uint32
	InvocationTimeout time.Duration
	GoModule          repositoryadapter.GoModuleTool
	Snapshots         []repositoryadapter.GitSnapshotRegistration
	Policies          []projectrecords.CurrentAttemptPolicyConfig
}

type nativeGoSourceRoutes struct {
	attempts  *CodexAttemptRoutes
	providers nativeGoProviders
	policy    *projectrecords.PolicyStore
	timeout   time.Duration
}

func validateNativeSourcePolicies(cfg NativeGoSourceConfig) error {
	for _, policy := range cfg.Policies {
		if policy.Caller != cfg.Caller || policy.Operation != nativeGoSourceTool {
			return errors.New("native source policies must belong to the enrolled source operation")
		}
	}
	return nil
}
