//go:build darwin && arm64

package broker

import (
	"context"
	"errors"
	"time"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
	projectrecords "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	repositoryadapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// NativeGoSourceConfig is the trusted deployment input for one native session.
type NativeGoSourceConfig struct {
	Enabled           bool
	StandaloneReview  StandaloneReviewer `json:"-"`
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
	Examination       *repositoryadapter.ExaminationIndex        `json:"-"`
	DraftRuleAnchor   *projectrecords.DraftRuleAnchor            `json:"-"`
	PlanningEnabled   bool                                       `json:"-"`
	PlanningEvidence  *modeladapter.PlanningEvidenceProjection   `json:"-"`
	BindPlanningHost  func(context.Context, *PlanningHost) error `json:"-"`

	StandaloneQualification []byte `json:"-"`
}

const (
	nativePlanningStartTool    = "syseng_plan_start"
	nativePlanningContinueTool = "syseng_plan_continue"
)

type nativeGoSourceRoutes struct {
	examine     CatalogDispatch
	reviewer    StandaloneReviewer
	managed     *gateway.ManagedFirstUse
	needs       *nativeNeeds
	draftWriter *projectrecords.DraftWriter
	attempts    *CodexAttemptRoutes
	providers   nativeGoProviders
	policy      *projectrecords.PolicyStore
	timeout     time.Duration

	qualification []byte
}

func validateNativeSourcePolicies(cfg NativeGoSourceConfig) error {
	var startEnrolled, continueEnrolled bool
	var examine, validate int
	for _, policy := range cfg.Policies {
		if policy.Caller != cfg.Caller {
			return errors.New("native agent policies must match the enrolled caller and cataloged operation")
		}
		switch policy.Operation {
		case nativeGoSourceTool, observationwire.DesignOperation:
		case observationwire.ExamineOperation:
			examine++
		case observationwire.ValidateOperation:
			validate++
		case nativePlanningStartTool:
			if !cfg.PlanningEnabled {
				return errors.New("native Planning policy is present while Planning is disabled")
			}
			startEnrolled = true
		case nativePlanningContinueTool:
			if !cfg.PlanningEnabled {
				return errors.New("native Planning policy is present while Planning is disabled")
			}
			continueEnrolled = true
		default:
			return errors.New("native agent policies must match the enrolled caller and cataloged operation")
		}
	}
	if cfg.Examination != nil || examine+validate > 0 {
		if !observationwire.NativeExaminationEnabled() || cfg.Examination == nil || examine != 1 || validate != 1 || cfg.PlanningEnabled || cfg.Examination.Scope.ProjectId != cfg.Caller.ProjectId {
			return errors.New("incomplete native examination enrollment")
		}
	}
	if !cfg.PlanningEnabled {
		if cfg.PlanningEvidence != nil || cfg.BindPlanningHost != nil {
			return errors.New("protected native Planning evidence cannot be supplied while Planning is disabled")
		}
		return nil
	}
	if !brokercontracts.PlanningAdmissionEnabled() {
		return errors.New("native Planning source host requires enabled Planning admission")
	}
	if cfg.Caller.Role != contracts.CallerRoleAgent || cfg.PlanningEvidence == nil || cfg.BindPlanningHost == nil {
		return errors.New("native Planning source host requires an enrolled agent, protected planning evidence and host binder")
	}
	if cfg.PlanningEvidence.Scope.ProjectId != cfg.Caller.ProjectId || !startEnrolled || !continueEnrolled {
		return errors.New("native Planning source host requires exact project scope and both enrolled operations")
	}
	if _, _, err := (modeladapter.Adapter{Scope: cfg.PlanningEvidence.Scope}).PlanningReaders(*cfg.PlanningEvidence); err != nil {
		return err
	}
	return nil
}
