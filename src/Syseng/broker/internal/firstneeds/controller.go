package firstneeds

import (
	"context"
	"database/sql"
	"sync"
)

// Controller is scoped to a signed deployment. The trusted launcher retains
// both role connections. The control database belongs to the independent
// authority domain and must never be restored with project or broker data.
type Controller struct {
	spec             InstallSpec
	last             Request
	peers            [2]Endpoint
	control, journal *sql.DB
	mu               sync.Mutex
	acquire          func(context.Context) (func(), error)
}
