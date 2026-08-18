package solana

import (
	"testing"

	"github.com/gagliardetto/solana-go"
)

func TestSignSOLTransfer(t *testing.T) {
	key, err := solana.NewRandomPrivateKey()
	if err != nil {
		t.Fatal(err)
	}

	plan := TransferPlan{
		From:      key.PublicKey().String(),
		To:        key.PublicKey().String(),
		Lamports:  1,
		Blockhash: "11111111111111111111111111111111",
	}

	built, err := BuildSOLTransfer(plan)
	if err != nil {
		t.Fatal(err)
	}

	signed, err := SignSOLTransfer(built, key)
	if err != nil {
		t.Fatal(err)
	}

	if len(signed.Signatures) == 0 {
		t.Fatal("expected transaction signature")
	}

	if len(signed.Raw) == 0 {
		t.Fatal("expected serialized transaction")
	}
}
