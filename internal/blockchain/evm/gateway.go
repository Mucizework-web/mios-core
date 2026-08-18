package evm

type Gateway struct {
RPC string
}

type TransactionInspection struct {
Hash      string `json:"hash"`
Block     uint64 `json:"block,omitempty"`
Confirmed bool   `json:"confirmed"`
Success   bool   `json:"success"`
}
