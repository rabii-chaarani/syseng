package firstneeds

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
)

type Operations interface {
	Interview() owner.FirstNeedsOrderObservations
	Preflight(context.Context, owner.FirstNeedsOrderObservations) (owner.FirstNeedsSelectionDecision, *owner.FirstNeedsPreflight, *string)
	Create(context.Context, owner.FirstNeedsPreflight, bc.StagedEffect) *owner.FirstNeedsWriterObservation
	Current(context.Context, bc.UC01FirstNeedsEffectKey) (*bc.UC01FirstNeedsRead, *bc.UC01FirstNeedsReadback)
	RecoveryRequest() owner.RecheckFirstNeedsSettlement
	Recover(context.Context, owner.RecheckFirstNeedsSettlement) (*bc.UC01FirstNeedsEffectKey, *bc.UC01FirstNeedsRead, *bc.UC01FirstNeedsReadback)
}
