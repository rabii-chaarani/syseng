//go:build !syseng_codebasegraph || !darwin || !arm64

package firstneeds

func n1Scoped(InstallSpec) bool { return false }
