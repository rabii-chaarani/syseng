package gateway

import (
	"database/sql"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	owner "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

type FirstUseGrant = first.Grant
type FirstUseRequest = first.Request
type FirstUseState = first.State

// ManagedFirstUse is private deployment wiring, never decoded from an
// agent call. Journal must be an independently provisioned protected store.
type ManagedFirstUse struct {
	Authority first.Authority
	Journal   *sql.DB
	Records   first.Records
}

var errFirstUse = errors.New("managed first-use evidence unavailable")

func (m *ManagedFirstUse) configured() bool {
	return m != nil && m.Authority != nil && m.Records != nil && m.Journal != nil
}

type firstRun struct {
	*ManagedFirstUse
	started   bool
	recovery  *owner.RecheckFirstNeedsSettlement
	authority *sourcePublicationAuthority
	interview owner.FirstNeedsOrderObservations
	selected  *owner.FirstNeedsPreflight
	session   bc.UC01ManagedFirstNeedsSession
	original  *bc.UC01FirstNeedsEffectKey
	reference string
}
