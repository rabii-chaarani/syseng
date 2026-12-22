package designwork

import "errors"

var ErrDraftPermissionDenied = errors.New("draft permission denied")

// Edit has a two-result API. Preserve an observed commit when readback fails.
var ErrDraftCommittedUnread = errors.New("draft committed but readback failed")
