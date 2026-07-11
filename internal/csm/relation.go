package csm

import "github.com/mios-platform/mios/internal/core"

type RelationType string

const (
	RelationInheritance RelationType = "inherits"
)

type Relation struct {
	ID     core.ID
	Type   RelationType
	Source core.ID
	Target core.ID
}
