package designcontrol

import (
	"context"
	"crypto/rand"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
)

func (r *draftRun) bindRegistration(p modelruntime.Providers) {
	site, callback := BindSysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationIdentifyProvider(
		func(ctx context.Context, in SysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationIdentifyProviderInput) (SysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationIdentifyProviderOutput, error) {
			var out SysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationIdentifyProviderOutput
			if !sameScenarioWireValue(in.Settled, r.settled) || !sameScenarioWireValue(in.Source, r.work.Commit.Source) || in.ValidationIdentity != r.effect.Staged.DraftUpdate.Validation {
				return out, errDesignUnavailable
			}
			r.registration = bc.UC01DraftValidationRegistration{Exchange: r.exchange(), ExpectedDesignVersion: r.settled.DesignVersion, Source: r.source, EffectId: rand.Text(), Validation: in.ValidationIdentity}
			out.Staged = &bc.StagedEffect{EffectId: r.registration.EffectId, Target: r.attempt.Caller.ProjectId, Kind: bc.EffectKindUpdateProject, DraftValidationRegistration: &r.registration}
			out.RecordUpdate = &bc.ProjectRecordUpdate{Caller: r.attempt.Caller, DraftValidationRegistration: &r.registration}
			return out, nil
		})
	p[site] = callback
	site, callback = BindSysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationRegisterProvider(
		func(ctx context.Context, in SysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationRegisterProviderInput) (SysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationRegisterProviderOutput, error) {
			var out SysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationRegisterProviderOutput
			if in.Staged.EffectId != r.registration.EffectId || in.Staged.Target != r.attempt.Caller.ProjectId || in.RecordUpdate.Caller != r.attempt.Caller || !sameScenarioWireValue(in.Staged.DraftValidationRegistration, &r.registration) || !sameScenarioWireValue(in.RecordUpdate.DraftValidationRegistration, &r.registration) {
				return out, errDesignUnavailable
			}
			// Register returns no receipt. An uncertain acknowledgement can only be
			// resolved by the existing independent read of this exact registration.
			r.registrationErr = r.records.Register(ctx, r.attempt, r.registration, r.check())
			return out, nil
		})
	p[site] = callback
	site, callback = BindSysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationSelectReadProvider(
		func(ctx context.Context, in SysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationSelectReadProviderInput) (SysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationSelectReadProviderOutput, error) {
			var out SysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationSelectReadProviderOutput
			if !sameScenarioWireValue(in.Registration, r.registration) {
				return out, errDesignUnavailable
			}
			r.selection = bc.UC01DraftRegistrationRead{Exchange: r.exchange(), Registration: r.registration}
			out.Selection = &r.selection
			return out, nil
		})
	p[site] = callback
	site, callback = BindSysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationReadRegistrationProvider(
		func(ctx context.Context, in SysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationReadRegistrationProviderInput) (SysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationReadRegistrationProviderOutput, error) {
			var out SysengUC01GovernedValidationRegistrationSettlePreparedDraftRegistrationReadRegistrationProviderOutput
			if !sameScenarioWireValue(in.Selection, r.selection) {
				return out, errDesignUnavailable
			}
			read, err := r.records.ReadRegistration(ctx, r.attempt, r.selection, r.check())
			if err != nil || read == nil || !sameScenarioWireValue(read.Request, r.selection) {
				return out, errDesignUnavailable
			}
			r.read = read
			out.Observation = read
			return out, nil
		})
	p[site] = callback
}
func (r *draftRun) bindValidation(p modelruntime.Providers) {
	site, callback := BindSysengUC01GovernedValidationRunRegisterAndObserveDraftValidationIdentifyValidationProvider(
		func(ctx context.Context, in SysengUC01GovernedValidationRunRegisterAndObserveDraftValidationIdentifyValidationProviderInput) (SysengUC01GovernedValidationRunRegisterAndObserveDraftValidationIdentifyValidationProviderOutput, error) {
			var out SysengUC01GovernedValidationRunRegisterAndObserveDraftValidationIdentifyValidationProviderOutput
			x := r.exchange()
			if r.read == nil || !currentRegistration(*r.read, x) || !sameScenarioWireValue(&in.Registration, r.read.Receipt) {
				return out, errDesignUnavailable
			}
			r.validation = bc.UC01RegisteredDraftValidation{Exchange: x, Registration: r.registration, RegisteredDesignVersion: *r.read.Receipt.RegisteredDesignVersion}
			out.Validation = &r.validation
			return out, nil
		})
	p[site] = callback
	site, callback = BindSysengUC01GovernedValidationRunRegisterAndObserveDraftValidationObserveProvider(
		func(ctx context.Context, in SysengUC01GovernedValidationRunRegisterAndObserveDraftValidationObserveProviderInput) (SysengUC01GovernedValidationRunRegisterAndObserveDraftValidationObserveProviderOutput, error) {
			var out SysengUC01GovernedValidationRunRegisterAndObserveDraftValidationObserveProviderOutput
			if !sameScenarioWireValue(in.Validation, r.validation) || r.peer.Request == nil || r.peer.Result == nil {
				return out, errDesignUnavailable
			}
			base := r.registration.Source.Base
			q := bc.ModelEvidenceCall{Operation: bc.ModelEvidenceOperationValidate, Scope: base.Scope, ModelEntry: base.ModelEntry, Exchange: &r.validation.Exchange, RegisteredDraftValidation: &r.validation}
			result := observeValidation(ctx, r.peer, q)
			r.stage, r.checked = checkedValidation(ctx, r.read.Receipt, q, result)
			if ctx.Err() != nil || result.RegisteredDraftValidation == nil || (r.checked == nil && r.stage.CheckEvidence == nil && r.stage.Outcome != api.UC01OutcomeTimedOut) {
				return out, errDesignUnavailable
			}
			out.Result = result.RegisteredDraftValidation
			return out, nil
		})
	p[site] = callback
}
