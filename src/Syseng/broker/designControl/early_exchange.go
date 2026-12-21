package designcontrol

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (session *earlySimulationProviderSession) exchange(ctx context.Context, call brokercontracts.EarlySimulationCall) (brokercontracts.EarlySimulationReceipt, error) {
	if call.Admission == nil && call.Launch == nil && call.TerminalLookup == nil ||
		call.Admission != nil && (call.Launch != nil || call.TerminalLookup != nil) ||
		call.Launch != nil && call.TerminalLookup != nil {
		return brokercontracts.EarlySimulationReceipt{}, errors.New("early simulation exchange requires exactly one operation")
	}
	requestID, err := session.nextRequestID()
	if err != nil {
		return brokercontracts.EarlySimulationReceipt{}, err
	}
	call.Exchange = brokercontracts.EvidenceExchange{InvocationId: session.dispatch.InvocationId, RequestId: requestID}
	if call.Exchange.InvocationId == "" || call.Exchange.RequestId == "" {
		return brokercontracts.EarlySimulationReceipt{}, errors.New("early simulation exchange identity is unavailable")
	}
	select {
	case <-ctx.Done():
		return brokercontracts.EarlySimulationReceipt{}, ctx.Err()
	case session.source.Port.EarlySimulationCall <- &call:
	}
	for {
		select {
		case <-ctx.Done():
			return brokercontracts.EarlySimulationReceipt{}, ctx.Err()
		case receipt, ok := <-session.source.Port.EarlySimulationReceipt:
			if !ok {
				return brokercontracts.EarlySimulationReceipt{}, errors.New("Operation Gateway closed the early simulation receipt lane")
			}
			if receipt == nil {
				return brokercontracts.EarlySimulationReceipt{}, errors.New("Operation Gateway returned an empty early simulation receipt")
			}
			if receipt.Exchange != call.Exchange {
				continue
			}
			if !matchingEarlyReceiptKind(call, *receipt) {
				return brokercontracts.EarlySimulationReceipt{}, errors.New("Operation Gateway returned an invalid early simulation receipt")
			}
			return *receipt, nil
		}
	}
}

func (session *earlySimulationProviderSession) nextRequestID() (string, error) {
	for {
		bytes := make([]byte, 16)
		if _, err := rand.Read(bytes); err != nil {
			return "", err
		}
		id := hex.EncodeToString(bytes)
		if _, exists := session.usedIDs[id]; exists {
			continue
		}
		session.usedIDs[id] = struct{}{}
		return id, nil
	}
}

func matchingEarlyReceiptKind(call brokercontracts.EarlySimulationCall, receipt brokercontracts.EarlySimulationReceipt) bool {
	if call.Admission != nil {
		return receipt.Admission != nil && receipt.Launch == nil && receipt.TerminalLookup == nil
	}
	if call.Launch != nil {
		return receipt.Admission == nil && receipt.Launch != nil && receipt.TerminalLookup == nil
	}
	return call.TerminalLookup != nil && receipt.Admission == nil && receipt.Launch == nil && receipt.TerminalLookup != nil
}
