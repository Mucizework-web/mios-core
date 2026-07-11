package mermaid

import (
	"strings"

	"github.com/mios-platform/mios/internal/core"
	"github.com/mios-platform/mios/internal/csm"
)

const inheritance = "Inheritance"

// Parse converts a minimal Mermaid classDiagram
// into a Canonical Semantic Model.
func Parse(input string) (*csm.Model, error) {

	model := csm.NewModel()

	lines := strings.Split(input, "\n")

	objectIDs := map[string]core.ID{}

	getObject := func(name string) core.ID {

		if id, ok := objectIDs[name]; ok {
			return id
		}

		id := core.ID("obj-" + name)

		objectIDs[name] = id

		model.AddObject(csm.Object{
			ID:   id,
			Kind: core.Kind("Entity"),
			Name: name,
		})

		return id
	}

	for _, raw := range lines {

		line := strings.TrimSpace(raw)

		if line == "" {
			continue
		}

		if line == "classDiagram" {
			continue
		}

		if strings.Contains(line, "<|--") {

			parts := strings.Split(line, "<|--")

			if len(parts) != 2 {
				continue
			}

			source := strings.TrimSpace(parts[0])
			target := strings.TrimSpace(parts[1])

			sourceID := getObject(source)
			targetID := getObject(target)

			model.AddRelation(csm.Relation{
				ID:     core.ID("rel-" + source + "-" + target),
				Type:   inheritance,
				Source: sourceID,
				Target: targetID,
			})

			continue
		}

		// Simple class declaration support
		getObject(line)
	}

	return model, nil
}
