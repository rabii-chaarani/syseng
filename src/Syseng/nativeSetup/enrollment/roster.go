//go:build syseng_enrollment

// Package enrollment implements the disposable DesktopDeployment handoff.
// It grants no business authority. The installer owns roster construction
// and validates the actual connected processes independently of wire data.
package enrollment

type Role uint8

const (
	ControllerRole Role = iota
	Broker
	Host
	Dispatch
)

func (r Role) peer() bool { return r >= Broker && r <= Dispatch }

type Identity struct {
	PID     uint32
	Version uint32
	Born    uint64
	CDHash  [20]byte
}

type Roster struct {
	Generation [32]byte
	Start, End int64
	Session    uint32
	Roles      [4]Identity
	Scope      [32]byte
	Grants     [3][32]byte
	Nodes      [3][2]uint64
	Probe      uint8
}

func (r Roster) valid() bool { return r.WellFormed(true) }
