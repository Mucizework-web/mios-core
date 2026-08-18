package gogen

import (
	"bytes"
	"fmt"

	"github.com/mios-platform/mios/internal/artifact"
	"github.com/mios-platform/mios/internal/csm"
)

func Generate(model *csm.Model) ([]artifact.Artifact, error) {

	var buffer bytes.Buffer

	buffer.WriteString("package generated\n\n")

	for _, obj := range model.Objects {

		fmt.Fprintf(
			&buffer,
			"type %s struct{}\n\n",
			obj.Name,
		)
	}

	for _, rel := range model.Relations {

		if rel.Type != "Inheritance" {
			continue
		}

		var source string
		var target string

		for _, obj := range model.Objects {

			if obj.ID == rel.Source {
				source = obj.Name
			}

			if obj.ID == rel.Target {
				target = obj.Name
			}
		}

		if source != "" && target != "" {

			fmt.Fprintf(
				&buffer,
				"type %s struct {\n\t%s\n}\n\n",
				target,
				source,
			)

		}
	}

	return []artifact.Artifact{
		{
			Name:    "generated.go",
			Content: buffer.Bytes(),
		},
	}, nil
}
