package designwork

import "errors"

var ErrDraftPermissionDenied = errors.New("draft permission denied")

// Edit has a two-result API. Preserve an observed commit when readback fails.
var ErrDraftCommittedUnread = errors.New("draft committed but readback failed")

// ErrDraftPrerequisiteMissing identifies an absent installation input.
// It never represents a failed or stale Records read.
var ErrDraftPrerequisiteMissing = errors.New("missing protected draft preparation input")
