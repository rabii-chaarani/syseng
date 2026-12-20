package engineeradmission

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type witnessKey struct{}
type ingressKey struct{}

type ingress struct {
	lifetime context.Context
	caller   contracts.AuthenticatedCaller
	payload  []byte
	consumed atomic.Bool
}

// WithVerifiedIngress records the caller and bytes after the broker resolves the protected channel.
func WithVerifiedIngress(parent context.Context, caller contracts.AuthenticatedCaller, payload []byte) (context.Context, func()) {
	ctx, cancel := context.WithCancel(parent)
	entry := &ingress{lifetime: ctx, caller: caller, payload: bytes.Clone(payload)}
	return context.WithValue(ctx, ingressKey{}, entry), func() {
		entry.consumed.Store(true)
		cancel()
	}
}

type witness struct {
	ingress   context.Context
	mu        sync.Mutex
	lifetime  context.Context
	caller    contracts.AuthenticatedCaller
	operation string
	payload   []byte
	request   contracts.InvestigateFeature
	used      bool
}

// BindInvestigation fixes the request to the catalogued UC06 type and trusted peer for one handler call.
func BindInvestigation(parent context.Context, caller contracts.AuthenticatedCaller, payload []byte) (context.Context, context.CancelFunc, error) {
	if parent == nil {
		return nil, nil, errors.New("UC06 admission requires a context")
	}
	if err := parent.Err(); err != nil {
		return nil, nil, err
	}
	if caller.Role != contracts.CallerRoleEngineer || strings.TrimSpace(caller.PrincipalId) == "" || strings.TrimSpace(caller.ProjectId) == "" {
		return nil, nil, errors.New("UC06 admission requires an authenticated engineer caller")
	}
	source, ok := parent.Value(ingressKey{}).(*ingress)
	if !ok || source == nil || source.lifetime.Err() != nil || source.caller != caller || !bytes.Equal(payload, source.payload) || !source.consumed.CompareAndSwap(false, true) {
		return nil, nil, errors.New("UC06 admission requires verified engineer workflow ingress")
	}
	payload = source.payload
	trimmed := bytes.TrimSpace(payload)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, nil, errors.New("UC06 admission requires one typed JSON object")
	}
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	var request contracts.InvestigateFeature
	if err := decoder.Decode(&request); err != nil {
		return nil, nil, errors.New("UC06 admission payload is not InvestigateFeature")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, nil, errors.New("UC06 admission payload must contain one JSON value")
	}
	if strings.TrimSpace(request.Model.SnapshotKey) == "" || strings.TrimSpace(request.Model.ModelEntry) == "" {
		return nil, nil, errors.New("UC06 admission requires a model snapshot and entry")
	}
	if request.Repository != nil && strings.TrimSpace(request.Repository.SnapshotKey) == "" {
		return nil, nil, errors.New("UC06 admission requires a snapshot key for a supplied repository selection")
	}
	operation := (contracts.InvestigateFeature{}).ModelType()
	if request.ModelType() != operation {
		return nil, nil, errors.New("UC06 admission operation is not the catalogued InvestigateFeature")
	}
	requestCtx, cancelRequest := context.WithCancel(parent)
	stop := context.AfterFunc(source.lifetime, cancelRequest)
	cancel := func() { stop(); cancelRequest() }
	entry := &witness{
		ingress:   source.lifetime,
		lifetime:  requestCtx,
		caller:    caller,
		operation: operation,
		payload:   payload,
		request:   request,
	}
	requestCtx = context.WithValue(requestCtx, witnessKey{}, entry)
	if err := requestCtx.Err(); err != nil {
		cancel()
		return nil, nil, err
	}
	return requestCtx, cancel, nil
}

// ConsumeInvestigation accepts the witness once, only for its original bytes and handler lifetime.
func ConsumeInvestigation(ctx context.Context, payload []byte) (contracts.AuthenticatedCaller, contracts.InvestigateFeature, error) {
	if ctx == nil {
		return contracts.AuthenticatedCaller{}, contracts.InvestigateFeature{}, errors.New("UC06 admission context is nil")
	}
	entry, ok := ctx.Value(witnessKey{}).(*witness)
	if !ok || entry == nil {
		return contracts.AuthenticatedCaller{}, contracts.InvestigateFeature{}, errors.New("UC06 admission witness is unavailable")
	}
	entry.mu.Lock()
	defer entry.mu.Unlock()
	if entry.lifetime.Err() != nil || entry.ingress.Err() != nil {
		return contracts.AuthenticatedCaller{}, contracts.InvestigateFeature{}, errors.New("UC06 admission witness has expired")
	}
	if err := ctx.Err(); err != nil {
		return contracts.AuthenticatedCaller{}, contracts.InvestigateFeature{}, errors.New("UC06 admission witness has expired")
	}
	if ctx.Value(witnessKey{}) != entry {
		return contracts.AuthenticatedCaller{}, contracts.InvestigateFeature{}, errors.New("UC06 admission witness belongs to another request")
	}
	if entry.used {
		return contracts.AuthenticatedCaller{}, contracts.InvestigateFeature{}, errors.New("UC06 admission witness has already been consumed")
	}
	entry.used = true
	if entry.operation != (contracts.InvestigateFeature{}).ModelType() || !bytes.Equal(payload, entry.payload) {
		return contracts.AuthenticatedCaller{}, contracts.InvestigateFeature{}, errors.New("UC06 admission does not match its typed request")
	}
	return entry.caller, entry.request, nil
}
