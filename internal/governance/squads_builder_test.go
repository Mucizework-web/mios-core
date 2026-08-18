package governance

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gagliardetto/solana-go"
	solanarpc "github.com/mios-platform/mios/internal/blockchain/solana"
)

func mockProgramConfig(t *testing.T) *httptest.Server {
	// ProgramConfig account data: anchor disc(8) + authority(32) + fee(8) + treasury(32) + reserved(64)
	disc := make([]byte, 8)
	authority := make([]byte, 32)
	fee := make([]byte, 8)
	treasury := make([]byte, 32)
	copy(treasury, solana.SystemProgramID[:])
	reserved := make([]byte, 64)
	data := disc
	data = append(data, authority...)
	data = append(data, fee...)
	data = append(data, treasury...)
	data = append(data, reserved...)
	encoded := base64.StdEncoding.EncodeToString(data)

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","result":{"context":{"slot":1},"value":{"data":["%s","base64"],"executable":false,"lamports":1000,"owner":"%s"}},"id":1}`+"\n", encoded, SquadsV4ProgramID)
	}))
}

func TestBuildMultisigCreateV2(t *testing.T) {
	server := mockProgramConfig(t)
	defer server.Close()

	creator := solana.NewWallet().PrivateKey
	createKey := solana.NewWallet().PrivateKey
	memberB := solana.NewWallet().PublicKey()

	plan := MultisigCreatePlan{
		Creator:         creator,
		CreateKey:       createKey,
		MemberB:         memberB,
		Threshold:       2,
		TimeLock:        0,
		RecentBlockhash: solana.MustHashFromBase58("11111111111111111111111111111111"),
	}

	gateway := solanarpc.New(server.URL)
	tx, err := BuildMultisigCreateV2(context.Background(), gateway, plan)
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	if tx == nil {
		t.Fatal("nil transaction")
	}

	if len(tx.Message.Instructions) != 1 {
		t.Fatalf("expected 1 instruction, got %d", len(tx.Message.Instructions))
	}

	inst := tx.Message.Instructions[0]
	programID := tx.Message.AccountKeys[inst.ProgramIDIndex]
	if !programID.Equals(SquadsProgramID()) {
		t.Fatalf("unexpected program id: %s", programID)
	}

	if len(inst.Data) < 8 {
		t.Fatalf("instruction data too short: %d", len(inst.Data))
	}

	disc := inst.Data[:8]
	expected := MultisigCreateV2Discriminator()
	for i := range disc {
		if disc[i] != expected[i] {
			t.Fatalf("discriminator mismatch at %d: %x vs %x", i, disc, expected)
		}
	}
}
