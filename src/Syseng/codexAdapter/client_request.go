package codexAdapter

import (
	"context"
	"errors"
	"reflect"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func receiveRequest(ctx context.Context, in <-chan contracts.AgentCall) (contracts.AgentCall, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case request, ok := <-in:
		if !ok {
			return nil, errors.New("MCP request channel is closed")
		}
		if missingValue(request) {
			return nil, errors.New("nil MCP request")
		}
		return request, ctx.Err()
	}
}

func missingValue(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return v.IsNil()
	}
	return false
}
