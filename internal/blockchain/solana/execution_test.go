package solana

import "testing"

func TestBuildSOLTransferValidation(t *testing.T) {
	_, err := BuildSOLTransfer(TransferPlan{})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestBuildSOLTransferRequiresBlockhash(t *testing.T) {
	_, err := BuildSOLTransfer(TransferPlan{
		From:     "11111111111111111111111111111111",
		To:       "11111111111111111111111111111111",
		Lamports: 1,
	})
	if err == nil {
		t.Fatal("expected blockhash validation error")
	}
}
