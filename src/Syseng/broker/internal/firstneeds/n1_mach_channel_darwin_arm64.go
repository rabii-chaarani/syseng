//go:build syseng_codebasegraph && cgo && darwin && arm64

package firstneeds

import (
	"bytes"
	"crypto/ed25519"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"os"
	"sync"
)

// N1MachEndpoint owns one signed, single-peer native channel for a first-needs lane.
type N1MachEndpoint struct {
	mu                  sync.Mutex
	base                *MachEndpoint
	wire                n1MachTransport
	role                Role
	spec                InstallSpec
	manifest            string
	controller          string
	connection          string
	brokerKey           ed25519.PrivateKey
	brokerIdentity      PilotProcess
	accepted            bool
	pending             *n1MachPending
	seenMessages        map[string]bool
	seenProofs          map[string]bool
	seenChallenges      map[string]bool
	seenReplyChallenges map[string]bool
	lastRequest         Request
	lastProof           N1MachReceived
}

// N1MachClient is the typed peer for one installed adapter or host lane.
type N1MachClient struct {
	mu                  sync.Mutex
	wire                n1MachTransport
	role                Role
	spec                InstallSpec
	manifest            string
	roleKey             ed25519.PrivateKey
	brokerPublic        ed25519.PublicKey
	identity            PilotProcess
	brokerPin           MachPin
	brokerPeer          PilotProcess
	signer              *LaunchSigner
	connection          string
	current             *n1MachPending
	hello               bool
	seenChallenges      map[string]bool
	seenProofs          map[string]bool
	seenReplyChallenges map[string]bool
}

func n1MachService(index int, channel bc.UC01ManagedChannel) (string, bool) {
	switch {
	case index == 0 && channel == bc.UC01ManagedChannelAgentDispatch:
		return n1AdapterService, true
	case index == 1 && channel == bc.UC01ManagedChannelHostObservation:
		return n1HostService, true
	default:
		return "", false
	}
}

func ListenN1Mach(pin MachPin, root ed25519.PublicKey, spec InstallSpec, signature []byte, index int, brokerKey ed25519.PrivateKey) (*N1MachEndpoint, error) {
	spec = spec.Frozen()
	if len(brokerKey) != ed25519.PrivateKeySize || index < 0 || index >= len(spec.Roles) {
		return nil, ErrUnverified
	}
	service, ok := n1MachService(index, spec.Roles[index].Channel)
	if !ok || pin.Service != service {
		return nil, ErrUnverified
	}
	base, err := ListenMach(pin, root, spec, signature, index)
	if err != nil {
		return nil, ErrUnverified
	}
	identity, err := PilotProcessIdentity(os.Getpid(), os.Geteuid(), os.Getegid())
	if err != nil {
		base.Close()
		return nil, ErrUnverified
	}
	return &N1MachEndpoint{base: base, wire: base.wire, role: base.role, spec: spec, manifest: base.manifest,
		controller: base.controller, connection: base.connection, brokerKey: bytes.Clone(brokerKey), brokerIdentity: identity,
		seenMessages: make(map[string]bool), seenProofs: make(map[string]bool), seenChallenges: make(map[string]bool),
		seenReplyChallenges: make(map[string]bool)}, nil
}

func DialN1Mach(pin MachPin, root ed25519.PublicKey, spec InstallSpec, signature []byte, index int, roleKey ed25519.PrivateKey, brokerPublic ed25519.PublicKey) (*N1MachClient, error) {
	spec = spec.Frozen()
	if index < 0 || index >= len(spec.Roles) || len(roleKey) != ed25519.PrivateKeySize || len(brokerPublic) != ed25519.PublicKeySize ||
		spec.Verify(root, signature) != nil || !bytes.Equal(roleKey.Public().(ed25519.PublicKey), spec.Roles[index].Public) {
		return nil, ErrUnverified
	}
	role := spec.Roles[index]
	service, ok := n1MachService(index, role.Channel)
	if !ok || pin.Service != service || role.PID != int64(os.Getpid()) {
		return nil, ErrUnverified
	}
	identity, err := PilotProcessIdentity(os.Getpid(), os.Geteuid(), os.Getegid())
	if err != nil {
		return nil, ErrUnverified
	}
	wire, err := openWire(pin, spec.Installation, string(role.Channel), false)
	if err != nil {
		return nil, ErrUnverified
	}
	manifest := Digest(spec.Bytes())
	signer := &LaunchSigner{key: bytes.Clone(roleKey), channel: role.Channel, installation: spec.Installation,
		manifest: manifest, caller: spec.Caller, used: make(map[string]bool)}
	return &N1MachClient{wire: wire, role: role, spec: spec, manifest: manifest, roleKey: bytes.Clone(roleKey),
		brokerPublic: bytes.Clone(brokerPublic), identity: identity, brokerPin: pin,
		brokerPeer: PilotProcess{PID: pin.PID, UID: pin.UID, Lifetime: wire.stamp, CodeHash: pin.Hash}, signer: signer,
		seenChallenges: make(map[string]bool), seenProofs: make(map[string]bool), seenReplyChallenges: make(map[string]bool)}, nil
}
