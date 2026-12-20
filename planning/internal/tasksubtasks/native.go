// The modeled native workers have independently observable filesystem and
// process lifetime obligations. Their scoped checks can finish separately
// while the parent still proves the combined behavior on the same build.
package tasksubtasks

import "strings"

var authorizedIPC = []criterion{
	{key: "authorizedRoutes", label: "authorized role routes", acceptance: "The host and engineer roles each reach their own protected endpoint."},
	{key: "wrongRoleDenial", label: "wrong-role refusal", acceptance: "The protected endpoint refuses a request from the wrong role."},
}

var scratchScope = criterion{key: "writeScope", label: "worker write scope", acceptance: "Assigned scratch allows writes and protected project paths deny writes under the worker identity."}

var windowsLifetime = criterion{key: "jobLifecycle", label: "Windows Job Object cleanup", acceptance: "Cancellation ends the original worker and its descendants, and the product Job Object drains."}

var macLifetime = criterion{key: "processLifecycle", label: "macOS process-group cleanup", acceptance: "Cancellation ends the original worker and its descendants using the modeled process group."}

// nativeCriteria applies the reviewed splits only at their owning boundary.
func (s Source) nativeCriteria() []criterion {
	platform, operation, _ := strings.Cut(s.implementationID(), ".")
	switch {
	case platform == "WindowsX64" && operation == "worker":
		return []criterion{scratchScope, windowsLifetime}
	case platform == "MacOSAppleSilicon" && operation == "worker":
		return []criterion{scratchScope, macLifetime}
	case (platform == "WindowsX64" || platform == "MacOSAppleSilicon") && operation == "ipc":
		return authorizedIPC
	default:
		return nil
	}
}
