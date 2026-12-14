package gateway

import (
	"slices"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func boundLaunch(e bc.UC01ManagedChannelEnrollment, p bc.UC01ManagedInboundLaunchProof) bool {
	registration := p.Enrollment
	grant := registration.ConsumedGrant
	required := []string{p.ChallengeConsumptionId, registration.RegistrationIdentity, registration.PublicVerificationKeyId, grant.LaunchHandoffIdentity, grant.ConsumedLaunchGrantId, grant.DeploymentControllerIdentity}
	return !slices.Contains(required, "") && registration.RoleArtifactIdentity == e.RoleArtifactIdentity &&
		registration.ProcessLifetimeIdentity == e.PeerLifetimeIdentity && grant.InstallationGeneration == e.Daemon.InstallationGeneration &&
		grant.Caller == e.Caller && grant.ProfileId == e.ProfileId && grant.SessionId == e.SessionId && grant.Channel == e.Channel
}
