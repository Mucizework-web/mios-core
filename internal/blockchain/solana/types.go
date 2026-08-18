package solana

type TransactionProgram struct {
	ProgramID string `json:"programId"`
}

type TransactionInstruction struct {
	ProgramID    string `json:"programId"`
	Data         string `json:"data,omitempty"`
	AccountIndex []int  `json:"accountIndex,omitempty"`
}

type TransactionInspection struct {
	Signature    string                   `json:"signature"`
	Slot         uint64                   `json:"slot,omitempty"`
	Finalized    bool                     `json:"finalized"`
	Success      bool                     `json:"success"`
	Fee          uint64                   `json:"fee,omitempty"`
	Lamports     uint64                   `json:"lamports,omitempty"`
	FeePayer     string                   `json:"feePayer,omitempty"`
	Signers      []string                 `json:"signers,omitempty"`
	Accounts     []string                 `json:"accounts,omitempty"`
	Programs     []TransactionProgram     `json:"programs,omitempty"`
	Instructions []TransactionInstruction `json:"instructions,omitempty"`
}
