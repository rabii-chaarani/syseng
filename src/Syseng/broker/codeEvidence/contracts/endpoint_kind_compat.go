package contracts

import contractsSysengBroker "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

// EndpointKind keeps the existing UC09 Go selector bound to the canonical broker type.
type EndpointKind = contractsSysengBroker.EndpointKind

const (
	EndpointKindFunctionEndpoint = contractsSysengBroker.EndpointKindFunctionEndpoint
	EndpointKindActionEndpoint   = contractsSysengBroker.EndpointKindActionEndpoint
)
