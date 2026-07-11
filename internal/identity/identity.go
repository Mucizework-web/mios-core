package identity

import (
	"time"

	"github.com/mios-platform/mios/internal/core"
)

type Identity struct {
	ID        core.ID
	Namespace core.Namespace
	Kind      core.Kind
	Version   core.Version
	CreatedAt time.Time
}
