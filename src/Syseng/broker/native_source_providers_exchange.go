package broker

import (
	"crypto/rand"
	"errors"
	"strings"
	"unicode/utf8"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func nativeSourceEvidenceExchange(invocationID string) (brokercontracts.EvidenceExchange, error) {
	if strings.TrimSpace(invocationID) == "" || !utf8.ValidString(invocationID) {
		return brokercontracts.EvidenceExchange{}, errors.New("UC05 evidence requires a valid invocation")
	}
	requestID := rand.Text()
	if requestID == "" {
		return brokercontracts.EvidenceExchange{}, errors.New("UC05 evidence request ID is unavailable")
	}
	return brokercontracts.EvidenceExchange{InvocationId: invocationID, RequestId: requestID}, nil
}
