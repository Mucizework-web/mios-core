package idl

type Instruction struct {
	Name          string   `json:"name"`
	Discriminator []byte   `json:"discriminator,omitempty"`
	Accounts      []string `json:"accounts,omitempty"`
	Args          []string `json:"args,omitempty"`
}

type Program struct {
	Name         string        `json:"name"`
	Network      string        `json:"network"`
	ProgramID    string        `json:"programId"`
	Version      string        `json:"version,omitempty"`
	Instructions []Instruction `json:"instructions,omitempty"`
}

type Registry struct {
	Programs []Program `json:"programs"`
}

func (r Registry) Find(programID string) *Program {
	for i := range r.Programs {
		if r.Programs[i].ProgramID == programID {
			return &r.Programs[i]
		}
	}
	return nil
}

func (p Program) FindInstruction(discriminator []byte) *Instruction {
	for i := range p.Instructions {
		if equalBytes(p.Instructions[i].Discriminator, discriminator) {
			return &p.Instructions[i]
		}
	}
	return nil
}

func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}

func Default() Registry {
	return Registry{
		Programs: []Program{
			{
				Name:      "PumpSwap AMM",
				Network:   "solana-mainnet",
				ProgramID: "pAMMBay6oceH9fJKBRHGP5D4bD4sWpmSwMn52FMfXEA",
				Version:   "0.1.0",
				Instructions: []Instruction{
					{
						Name:          "buy",
						Discriminator: []byte{102, 6, 61, 18, 1, 218, 235, 234},
					},
					{
						Name:          "sell",
						Discriminator: []byte{51, 230, 133, 164, 1, 127, 131, 173},
					},
				},
			},
		},
	}
}
