package idl

import "testing"

func TestRegistryFind(t *testing.T) {
	registry := Registry{
		Programs: []Program{
			{
				Name:      "Squads Multisig Program",
				Network:   "devnet",
				ProgramID: "SQDS4ep65T869zMMBKyuUq6aD6EgTu8psMjkvj52pCf",
				Version:   "2.1.0",
				Instructions: []Instruction{
					{
						Name: "multisigCreateV2",
						Accounts: []string{
							"programConfig",
							"treasury",
							"multisig",
							"creator",
							"systemProgram",
						},
					},
				},
			},
		},
	}

	p := registry.Find("SQDS4ep65T869zMMBKyuUq6aD6EgTu8psMjkvj52pCf")

	if p == nil {
		t.Fatal("program not found")
	}

	if p.Name != "Squads Multisig Program" {
		t.Fatalf("unexpected program: %s", p.Name)
	}

	if p.Version != "2.1.0" {
		t.Fatalf("unexpected version: %s", p.Version)
	}

	if len(p.Instructions) != 1 {
		t.Fatalf("expected 1 instruction, got %d", len(p.Instructions))
	}
}
