package csm

import "github.com/mios-platform/mios/internal/core"

type Model struct {
	Objects   []Object
	Relations []Relation
}

func NewModel() *Model {
	return &Model{
		Objects:   []Object{},
		Relations: []Relation{},
	}
}

func (m *Model) AddObject(obj Object) {
	m.Objects = append(m.Objects, obj)
}

func (m *Model) AddRelation(rel Relation) {
	m.Relations = append(m.Relations, rel)
}

func (m *Model) FindObject(id core.ID) *Object {

	for i := range m.Objects {
		if m.Objects[i].ID == id {
			return &m.Objects[i]
		}
	}

	return nil
}
