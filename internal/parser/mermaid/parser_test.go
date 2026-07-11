package mermaid

import "testing"

func TestParseClassDiagram(t *testing.T) {

	input := `
classDiagram

Animal <|-- Duck
Animal <|-- Fish
`

	model, err := Parse(input)

	if err != nil {
		t.Fatal(err)
	}

	if len(model.Objects) != 3 {
		t.Fatalf(
			"expected 3 objects, got %d",
			len(model.Objects),
		)
	}

	if len(model.Relations) != 2 {
		t.Fatalf(
			"expected 2 relations, got %d",
			len(model.Relations),
		)
	}

}
