package solana

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gagliardetto/solana-go/base58"
)

type Gateway struct {
	RPC    string
	Client *http.Client
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type RPCResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *RPCError       `json:"error,omitempty"`
}

type Health struct {
	Status string `json:"status"`
}

type AccountInfo struct {
	Address    string `json:"address"`
	Exists     bool   `json:"exists"`
	Owner      string `json:"owner,omitempty"`
	Lamports   uint64 `json:"lamports,omitempty"`
	Executable bool   `json:"executable,omitempty"`
	Data       []byte `json:"data,omitempty"`
}

func New(rpc string) *Gateway {
	return &Gateway{
		RPC:    rpc,
		Client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (g *Gateway) call(ctx context.Context, method string, params []any, out any) error {
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  params,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		g.RPC,
		bytes.NewReader(body),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	client := g.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("rpc http status %d: %s", resp.StatusCode, string(raw))
	}

	var envelope RPCResponse

	if err := json.Unmarshal(raw, &envelope); err != nil {
		return fmt.Errorf("invalid rpc response: %w", err)
	}

	if envelope.Error != nil {
		return fmt.Errorf(
			"rpc error %d: %s",
			envelope.Error.Code,
			envelope.Error.Message,
		)
	}

	if out == nil {
		return nil
	}

	return json.Unmarshal(envelope.Result, out)
}

func (g *Gateway) Health(ctx context.Context) (Health, error) {
	// Solana getHealth string "ok" veya {"status":"ok"} olarak donebilir.
	var raw string
	if err := g.call(ctx, "getHealth", nil, &raw); err != nil {
		return Health{}, err
	}
	if raw == "ok" {
		return Health{Status: "ok"}, nil
	}
	var result Health
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return Health{Status: raw}, nil
	}
	return result, nil
}

func (g *Gateway) Slot(ctx context.Context) (uint64, error) {
	var result uint64

	err := g.call(ctx, "getSlot", []any{
		map[string]any{
			"commitment": "finalized",
		},
	}, &result)

	return result, err
}

func (g *Gateway) RequestAirdrop(ctx context.Context, address string, lamports uint64) (string, error) {
	var result string
	err := g.call(ctx, "requestAirdrop", []any{address, lamports}, &result)
	return result, err
}

func (g *Gateway) Account(ctx context.Context, address string) (AccountInfo, error) {
	var result struct {
		Value *struct {
			Lamports   uint64 `json:"lamports"`
			Owner      string `json:"owner"`
			Executable bool   `json:"executable"`
			Data       [2]any `json:"data"`
		} `json:"value"`
	}

	err := g.call(ctx, "getAccountInfo", []any{
		address,
		map[string]any{
			"encoding":   "base64",
			"commitment": "finalized",
		},
	}, &result)

	if err != nil {
		return AccountInfo{}, err
	}

	if result.Value == nil {
		return AccountInfo{
			Address: address,
			Exists:  false,
		}, nil
	}

	info := AccountInfo{
		Address:    address,
		Exists:     true,
		Owner:      result.Value.Owner,
		Lamports:   result.Value.Lamports,
		Executable: result.Value.Executable,
	}

	if len(result.Value.Data) >= 2 {
		if s, ok := result.Value.Data[0].(string); ok {
			decoded, err := base64.StdEncoding.DecodeString(s)
			if err == nil {
				info.Data = decoded
			}
		}
	}

	return info, nil
}

func decodePubkey(v json.RawMessage) (string, error) {
	var s string

	if err := json.Unmarshal(v, &s); err == nil {
		return s, nil
	}

	var obj struct {
		Pubkey string `json:"pubkey"`
	}

	if err := json.Unmarshal(v, &obj); err == nil && obj.Pubkey != "" {
		return obj.Pubkey, nil
	}

	return "", fmt.Errorf("unsupported account key format: %s", string(v))
}

type SignatureInfo struct {
	Signature          string `json:"signature"`
	Slot               uint64 `json:"slot"`
	BlockTime          int64  `json:"blockTime"`
	ConfirmationStatus string `json:"confirmationStatus"`
	Err                any    `json:"err"`
	Memo               string `json:"memo"`
}

func (g *Gateway) SignaturesForAddress(
	ctx context.Context,
	address string,
	limit int,
) ([]SignatureInfo, error) {
	var result []SignatureInfo
	err := g.call(ctx, "getSignaturesForAddress", []any{
		address,
		map[string]any{"limit": limit},
	}, &result)
	return result, err
}

type SignatureStatus struct {
	Slot               uint64 `json:"slot"`
	Confirmations      uint64 `json:"confirmations"`
	ConfirmationStatus string `json:"confirmationStatus"`
	Err                any    `json:"err"`
}

type SignatureStatusResponse struct {
	Value []*SignatureStatus `json:"value"`
}

func (g *Gateway) SignatureStatuses(
	ctx context.Context,
	signatures []string,
) ([]SignatureStatus, error) {
	var result SignatureStatusResponse
	err := g.call(ctx, "getSignatureStatuses", []any{signatures, map[string]any{"searchTransactionHistory": true}}, &result)
	if err != nil {
		return nil, err
	}
	var out []SignatureStatus
	for _, v := range result.Value {
		if v == nil {
			out = append(out, SignatureStatus{})
			continue
		}
		out = append(out, *v)
	}
	return out, nil
}

func (g *Gateway) Transaction(
	ctx context.Context,
	signature string,
) (TransactionInspection, error) {

	statuses, err := g.SignatureStatuses(ctx, []string{signature})
	if err != nil {
		return TransactionInspection{}, err
	}

	if len(statuses) == 0 || statuses[0].ConfirmationStatus != "finalized" {
		return TransactionInspection{
			Signature: signature,
			Finalized: false,
			Success:   false,
		}, nil
	}

	var result *struct {
		Slot uint64 `json:"slot"`
		Meta *struct {
			Err any    `json:"err"`
			Fee uint64 `json:"fee"`
			InnerInstructions []struct {
				Index        int `json:"index"`
				Instructions []struct {
					Accounts       []int  `json:"accounts"`
					Data           string `json:"data"`
					ProgramIDIndex int    `json:"programIdIndex"`
				} `json:"instructions"`
			} `json:"innerInstructions"`
		} `json:"meta"`

		Transaction struct {
			Message struct {
				AccountKeys []json.RawMessage `json:"accountKeys"`

				Instructions []struct {
					Accounts       []int  `json:"accounts"`
					Data           string `json:"data"`
					ProgramIDIndex int    `json:"programIdIndex"`
				} `json:"instructions"`
			} `json:"message"`
		} `json:"transaction"`
	}

	err = g.call(ctx, "getTransaction", []any{
		signature,
		map[string]any{
			"encoding":                       "json",
			"commitment":                     "finalized",
			"maxSupportedTransactionVersion": 0,
		},
	}, &result)

	if err != nil {
		return TransactionInspection{}, err
	}

	if result == nil {
		return TransactionInspection{
			Signature: signature,
			Finalized: false,
			Success:   false,
		}, nil
	}

	success := result.Meta != nil && result.Meta.Err == nil

	inspection := TransactionInspection{
		Signature: signature,
		Slot:      result.Slot,
		Finalized: true,
		Success:   success,
	}

	if result.Meta != nil {
		inspection.Fee = result.Meta.Fee
	}

	accounts := make([]string, 0, len(result.Transaction.Message.AccountKeys))
	for _, raw := range result.Transaction.Message.AccountKeys {
		pk, err := decodePubkey(raw)
		if err != nil {
			return TransactionInspection{}, err
		}
		accounts = append(accounts, pk)
	}
	inspection.Accounts = accounts
	if len(accounts) > 0 {
		inspection.FeePayer = accounts[0]
	}

	const systemProgramID = "11111111111111111111111111111111"

	for _, instruction := range result.Transaction.Message.Instructions {
		index := instruction.ProgramIDIndex

		if index < 0 || index >= len(result.Transaction.Message.AccountKeys) {
			continue
		}

		programID, err := decodePubkey(
			result.Transaction.Message.AccountKeys[index],
		)
		if err != nil {
			return TransactionInspection{}, err
		}

		if programID == "" {
			continue
		}

		inspection.Programs = append(
			inspection.Programs,
			TransactionProgram{
				ProgramID: programID,
			},
		)

		inspection.Instructions = append(
			inspection.Instructions,
			TransactionInstruction{
				ProgramID:    programID,
				Data:         instruction.Data,
				AccountIndex: instruction.Accounts,
			},
		)

		if programID == systemProgramID && len(instruction.Accounts) >= 2 {
			lamports, ok := decodeSystemTransferLamports(instruction.Data)
			if ok {
				inspection.Lamports += lamports
			}
		}
	}

	if result.Meta != nil {
		for _, inner := range result.Meta.InnerInstructions {
			for _, instruction := range inner.Instructions {
				index := instruction.ProgramIDIndex
				if index < 0 || index >= len(result.Transaction.Message.AccountKeys) {
					continue
				}

				programID, err := decodePubkey(
					result.Transaction.Message.AccountKeys[index],
				)
				if err != nil || programID == "" {
					continue
				}

				inspection.Programs = append(
					inspection.Programs,
					TransactionProgram{ProgramID: programID},
				)

				inspection.Instructions = append(
					inspection.Instructions,
					TransactionInstruction{
						ProgramID:    programID,
						Data:         instruction.Data,
						AccountIndex: instruction.Accounts,
					},
				)

				if programID == systemProgramID && len(instruction.Accounts) >= 2 {
					lamports, ok := decodeSystemTransferLamports(instruction.Data)
					if ok {
						inspection.Lamports += lamports
					}
				}
			}
		}
	}

	return inspection, nil
}

// decodeSystemTransferLamports decodes a SystemProgram transfer instruction
// (discriminator 2, u64 lamports) from the base58 data string.
func decodeSystemTransferLamports(data string) (uint64, bool) {
	if data == "" {
		return 0, false
	}

	bytes, err := base58.Decode(data)
	if err != nil {
		return 0, false
	}

	if len(bytes) < 12 {
		return 0, false
	}

	if binary.LittleEndian.Uint32(bytes[0:4]) != 2 {
		return 0, false
	}

	return binary.LittleEndian.Uint64(bytes[4:12]), true
}

type LatestBlockhash struct {
	Blockhash            string `json:"blockhash"`
	LastValidBlockHeight uint64 `json:"lastValidBlockHeight"`
}

func (g *Gateway) LatestBlockhash(ctx context.Context) (LatestBlockhash, error) {
	var result struct {
		Value LatestBlockhash `json:"value"`
	}

	err := g.call(
		ctx,
		"getLatestBlockhash",
		[]any{
			map[string]any{
				"commitment": "finalized",
			},
		},
		&result,
	)
	if err != nil {
		return LatestBlockhash{}, err
	}

	if result.Value.Blockhash == "" {
		return LatestBlockhash{}, fmt.Errorf("RPC returned empty latest blockhash")
	}

	return result.Value, nil
}
