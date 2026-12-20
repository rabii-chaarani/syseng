//go:build darwin && arm64

package broker

import (
	"errors"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	projectrecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	repositoryadapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// NativeGoSourceConfig is the trusted deployment input for one native session.
type NativeGoSourceConfig struct {
	Enabled           bool
	DesignEnabled     bool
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
	DraftRuleAnchor   *projectrecords.DraftRuleAnchor `json:"-"`
}

type nativeGoSourceRoutes struct {
	managed   *gateway.ManagedFirstUse
	attempts  *CodexAttemptRoutes
	providers nativeGoProviders
	policy    *projectrecords.PolicyStore
	timeout   time.Duration
}

func validateNativeSourcePolicies(cfg NativeGoSourceConfig) error {
	for _, policy := range cfg.Policies {
		if policy.Caller != cfg.Caller || policy.Operation != nativeGoSourceTool && policy.Operation != observationwire.DesignOperation {
			return errors.New("native agent policies must match the enrolled caller and cataloged operation")
		}
	}
	return nil
}
