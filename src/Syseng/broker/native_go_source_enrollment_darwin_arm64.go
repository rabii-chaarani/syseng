//go:build darwin && arm64

package broker

import (
	"errors"
)

func nativeGoDispatchSession(cfg NativeGoSourceConfig) UnixAgentDispatchSession {
	return UnixAgentDispatchSession{Caller: cfg.Caller, ProfileID: cfg.ProfileID, SessionID: cfg.SessionID, Route: nativeGoSourceTool}
}

func validateNativeGoSourceConfig(cfg NativeGoSourceConfig) error {
	if !cfg.Enabled || !nativeGoDispatchSession(cfg).valid() || cfg.InvocationTimeout <= 0 {
		return errors.New("native source generation requires an enabled, bounded enrollment")
	}
	if cfg.HostPID <= 0 || cfg.AdapterPID <= 0 || cfg.HostPID == cfg.AdapterPID || cfg.ObservationSocket == cfg.DispatchSocket {
		return errors.New("native source generation requires distinct enrolled roles and sockets")
	}
	if err := validateNativeSourcePolicies(cfg); err != nil {
		return err
	}
	return validateNativeSourcePaths(cfg)
}
