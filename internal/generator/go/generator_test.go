package gogen

import (
	"strings"
	"testing"

	"github.com/mios-platform/mios/internal/core"
	"github.com/mios-platform/mios/internal/csm"
)

func TestGenerateInheritance(t *testing.T) {

	model := csm.NewModel()

	animalID := core.ID("obj-Animal")
	duckID := core.ID("obj-Duck")

	model.AddObject(
		csm.Object{
			ID:   animalID,
			Name: "Animal",
			Kind: "Entity",
		},
	)

	model.AddObject(
		csm.Object{
			ID:   duckID,
			Name: "Duck",
			Kind: "Entity",
		},
	)

	model.AddRelation(
		csm.Relation{
			ID:     "rel-1",
			Type:   "Inheritance",
			Source: animalID,
			Target: duckID,
		},
	)

	artifacts, err := Generate(model)

	if err != nil {
		t.Fatal(err)
	}

	if len(artifacts) != 1 {
		t.Fatalf(
			"expected 1 artifact, got %d",
			len(artifacts),
		)
	}

	content := string(artifacts[0].Content)

	checks := []string{
		"type Animal struct{}",
		"type Duck struct",
		"Animal",
	}

	for _, check := range checks {

		if !strings.Contains(content, check) {

			t.Fatalf(
				"missing generated content: %s",
				check,
			)

		}
	}

}
