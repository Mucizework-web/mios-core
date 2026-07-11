package csm_test

import (
	"testing"

	"github.com/mios-platform/mios/internal/core"
	"github.com/mios-platform/mios/internal/csm"
)

func TestModel_AddObject(t *testing.T) {

	m := csm.NewModel()

	m.AddObject(csm.Object{
		ID:   core.ID("animal"),
		Kind: core.Kind("Entity"),
		Name: "Animal",
	})

	m.AddObject(csm.Object{
		ID:   core.ID("duck"),
		Kind: core.Kind("Entity"),
		Name: "Duck",
	})

	m.AddObject(csm.Object{
		ID:   core.ID("fish"),
		Kind: core.Kind("Entity"),
		Name: "Fish",
	})

	if len(m.Objects) != 3 {
		t.Fatalf("expected 3 objects, got %d", len(m.Objects))
	}
}

func TestModel_FindObject(t *testing.T) {

	m := csm.NewModel()

	m.AddObject(csm.Object{
		ID:   core.ID("animal"),
		Kind: core.Kind("Entity"),
		Name: "Animal",
	})

	obj := m.FindObject(core.ID("animal"))

	if obj == nil {
		t.Fatal("object not found")
	}

	if obj.Name != "Animal" {
		t.Fatal("invalid object")
	}
}

func TestModel_AddRelation(t *testing.T) {

	m := csm.NewModel()

	m.AddRelation(csm.Relation{
		ID:     core.ID("rel1"),
		Type:   csm.RelationInheritance,
		Source: core.ID("animal"),
		Target: core.ID("duck"),
	})

	if len(m.Relations) != 1 {
		t.Fatalf("expected 1 relation, got %d", len(m.Relations))
	}
}
