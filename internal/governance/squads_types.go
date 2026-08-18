package governance

import "github.com/gagliardetto/solana-go"

// Multisig, Squads V4 multisig hesabının modelidir.
type Multisig struct {
	CreateKey   solana.PublicKey `json:"create_key"`
	Pda         solana.PublicKey `json:"pda"`
	Members     []Member         `json:"members"`
	Threshold   uint8            `json:"threshold"`
	TimeLock    uint32           `json:"time_lock"`
	Permissions uint16           `json:"permissions"`
}

// Member, multisig üyesini temsil eder.
type Member struct {
	Key         solana.PublicKey `json:"key"`
	Permissions uint8            `json:"permissions"`
}

// Vault, Squads V4 vault PDA modelidir.
type Vault struct {
	Index       uint8            `json:"index"`
	MultisigPda solana.PublicKey `json:"multisig_pda"`
	Pda         solana.PublicKey `json:"pda"`
	Authority   solana.PublicKey `json:"authority"`
}

// SquadsProposal, Squads V4 proposal PDA modelidir.
type SquadsProposal struct {
	MultisigPda      solana.PublicKey   `json:"multisig_pda"`
	TransactionIndex uint64             `json:"transaction_index"`
	Pda              solana.PublicKey   `json:"pda"`
	Approved         []solana.PublicKey `json:"approved"`
	Rejected         []solana.PublicKey `json:"rejected"`
	Executed         bool               `json:"executed"`
}

// SquadsTransaction, Squads V4 vault transaction PDA modelidir.
type SquadsTransaction struct {
	MultisigPda  solana.PublicKey               `json:"multisig_pda"`
	Index        uint64                         `json:"index"`
	Pda          solana.PublicKey               `json:"pda"`
	Creator      solana.PublicKey               `json:"creator"`
	Instructions []SquadsTransactionInstruction `json:"instructions"`
}

// SquadsTransactionInstruction, Squads vault transaction'ındaki tek
// bir instruction'ı temsil eder.
type SquadsTransactionInstruction struct {
	Program    solana.PublicKey   `json:"program"`
	Accounts   []solana.PublicKey `json:"accounts"`
	DataBase58 string             `json:"data_base58"`
}
