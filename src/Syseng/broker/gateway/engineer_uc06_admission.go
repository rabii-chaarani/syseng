package gateway

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	engineeradmission "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type EngineerUC06Admission struct {
	evidence         brokercontracts.WorkflowDispatchPortPeer
	modelRunner      func(context.Context, brokercontracts.ModelEvidencePort) error
	repositoryRunner func(context.Context, brokercontracts.RepositoryEvidencePort) error
	admissionOnce    sync.Once
	admission        chan struct{}
	replyPending     bool
}

func NewEngineerUC06Admission(evidence brokercontracts.WorkflowDispatchPortPeer) *EngineerUC06Admission {
	return &EngineerUC06Admission{evidence: evidence}
}

// NewEngineerUC06AdmissionWithProviders opts selected calls into typed, context-aware evidence runners.
func NewEngineerUC06AdmissionWithProviders(
	evidence brokercontracts.WorkflowDispatchPortPeer,
	modelRunner func(context.Context, brokercontracts.ModelEvidencePort) error,
	repositoryRunner func(context.Context, brokercontracts.RepositoryEvidencePort) error,
) *EngineerUC06Admission {
	return &EngineerUC06Admission{evidence: evidence, modelRunner: modelRunner, repositoryRunner: repositoryRunner}
}

func (admission *EngineerUC06Admission) AdmitEngineerInvestigation(ctx context.Context, payload []byte) (contracts.InvestigationReply, error) {
	if ctx == nil {
		return contracts.InvestigationReply{}, errors.New("UC06 gateway admission requires a context")
	}
	if admission == nil {
		return contracts.InvestigationReply{}, errors.New("UC06 gateway admission is nil")
	}
	caller, request, err := engineeradmission.ConsumeInvestigation(ctx, payload)
	if err != nil {
		return contracts.InvestigationReply{}, err
	}
	if request.Selection == nil && (admission.evidence.Dispatch == nil || admission.evidence.Staged == nil) {
		return contracts.InvestigationReply{}, errors.New("UC06 Code Evidence dispatch port is incomplete")
	}
	invocationID, err := newEngineerInvocationID()
	if err != nil {
		return contracts.InvestigationReply{}, fmt.Errorf("create UC06 invocation ID: %w", err)
	}
	dispatch := brokercontracts.WorkflowDispatch{InvocationId: invocationID, Caller: caller, Request: request}

	// The generated peer has one uncorrelated staged-reply channel, so serialize its request/reply pair.
	admission.admissionOnce.Do(func() { admission.admission = make(chan struct{}, 1) })
	select {
	case <-ctx.Done():
		return contracts.InvestigationReply{}, ctx.Err()
	case admission.admission <- struct{}{}:
	}
	defer func() { <-admission.admission }()
	if request.Selection != nil {
		return admission.admitSelectedInvestigation(ctx, caller, request, invocationID)
	}
	// Retire the reply from a canceled dispatch before reusing its uncorrelated lane.
	if admission.replyPending {
		select {
		case <-ctx.Done():
			return contracts.InvestigationReply{}, ctx.Err()
		case _, ok := <-admission.evidence.Staged:
			admission.replyPending = false
			if !ok {
				return contracts.InvestigationReply{}, errors.New("UC06 Code Evidence reply port is closed")
			}
		}
	}
	if err := sendEngineerInvestigation(ctx, admission.evidence.Dispatch, dispatch); err != nil {
		return contracts.InvestigationReply{}, err
	}
	admission.replyPending = true
	select {
	case <-ctx.Done():
		return contracts.InvestigationReply{}, ctx.Err()
	case result, ok := <-admission.evidence.Staged:
		admission.replyPending = false
		if !ok {
			return contracts.InvestigationReply{}, errors.New("UC06 Code Evidence reply port is closed")
		}
		if err := ctx.Err(); err != nil {
			return contracts.InvestigationReply{}, err
		}
		if result == nil {
			return contracts.InvestigationReply{}, errors.New("UC06 Code Evidence returned no reply")
		}
		if len(result.Effects) != 0 {
			return contracts.InvestigationReply{}, errors.New("UC06 Code Evidence returned unapproved effects")
		}
		reply, ok := result.Reply.(contracts.InvestigationReply)
		if !ok {
			return contracts.InvestigationReply{}, fmt.Errorf("UC06 Code Evidence returned %T", result.Reply)
		}
		return reply, nil
	}
}

func sendEngineerInvestigation(ctx context.Context, port chan<- brokercontracts.WorkflowDispatch, dispatch brokercontracts.WorkflowDispatch) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	defer func() {
		if recover() != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
			} else {
				err = errors.New("UC06 Code Evidence dispatch port is closed")
			}
		}
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case port <- dispatch:
		return nil
	}
}

func newEngineerInvocationID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]), nil
}
