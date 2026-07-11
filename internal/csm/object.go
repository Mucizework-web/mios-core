package csm

import "github.com/mios-platform/mios/internal/core"

type Object struct {
	ID   core.ID
	Kind core.Kind
	Name string
}
