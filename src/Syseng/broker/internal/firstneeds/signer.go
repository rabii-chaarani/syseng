package firstneeds

import (
	"crypto/ed25519"
	"crypto/rand"
	"sync"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// LaunchSigner lives in one enrolled role process. Its private key and
// consumption history never enter the broker's restorable files. Loss of
// this process requires fresh deployment enrollment, not a new signer
// claiming the previous identity.
type LaunchSigner struct {
	mu                               sync.Mutex
	key                              ed25519.PrivateKey
	channel                          bc.UC01ManagedChannel
	installation, manifest, expected string
	caller                           api.AuthenticatedCaller
	used                             map[string]bool
	reserved, revoked                bool
}

func NewLaunchSigner(channel bc.UC01ManagedChannel, installation string, caller api.AuthenticatedCaller, expected string) (*LaunchSigner, error) {
	if installation == "" || caller.Role != api.CallerRoleAgent || expected == "" {
		return nil, ErrUnverified
	}
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return &LaunchSigner{key: key, channel: channel, installation: installation, caller: caller, expected: expected, used: make(map[string]bool)}, nil
}

func (s *LaunchSigner) Public() ed25519.PublicKey { return s.key.Public().(ed25519.PublicKey) }
