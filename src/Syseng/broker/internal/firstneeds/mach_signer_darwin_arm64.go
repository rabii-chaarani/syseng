//go:build cgo

package firstneeds

import (
	"context"
	"encoding/json"
)

func (s *LaunchSigner) ServeMach(ctx context.Context, p MachPin) error {
	w, err := openWire(p, s.installation, string(s.channel), false)
	if err != nil {
		return err
	}
	defer w.close()
	if err := w.hello(ctx); err != nil {
		return err
	}
	for {
		data, err := w.receive(ctx, brokerChallenge)
		if err != nil {
			return err
		}
		var c Challenge
		if json.Unmarshal(data, &c) != nil {
			return ErrUnverified
		}
		reply, err := s.Respond(c)
		if err != nil || ctx.Err() != nil || w.send(roleSignature, reply) != nil {
			return ErrUnverified
		}
	}
}
