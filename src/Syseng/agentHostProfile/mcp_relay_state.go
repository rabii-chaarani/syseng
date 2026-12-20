package agentHostProfile

import (
	"context"
	"sync"
)

type nativeIDKey struct {
	isString bool
	text     string
	integer  int64
}

type relayState struct {
	mu        sync.Mutex
	used      map[nativeIDKey]struct{}
	pending   map[nativeIDKey]struct{}
	observers map[nativeIDKey]context.CancelCauseFunc
	changed   chan struct{}
	callbacks sync.WaitGroup
}

func newRelayState() *relayState {
	return &relayState{
		used:      make(map[nativeIDKey]struct{}),
		pending:   make(map[nativeIDKey]struct{}),
		observers: make(map[nativeIDKey]context.CancelCauseFunc),
		changed:   make(chan struct{}),
	}
}
