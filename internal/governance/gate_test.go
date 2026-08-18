package governance

import (
	"os"
	"testing"
)

func validInput() TransferInput {
	return TransferInput{
		Network:    "solana-devnet",
		From:       "EAAC",
		To:         "dev2",
		FeePayer:   "EAAC",
		Lamports:   1,
		Signer:     "EAAC",
		Treasury:   "EAAC",
		Balance:    10000000,
		Simulation: true,
		Evidence:   true,
	}
}

func TestValidateValidTransfer(t *testing.T) {
	if err := Validate(validInput()); err != nil {
		t.Fatalf("expected valid transfer, got %v", err)
	}
}

func TestValidateEmptyDestination(t *testing.T) {
	in := validInput()
	in.To = ""
	if err := Validate(in); err == nil {
		t.Fatal("expected error for empty destination")
	}
}

func TestValidateSameSourceAndDestination(t *testing.T) {
	in := validInput()
	in.To = in.From
	if err := Validate(in); err == nil {
		t.Fatal("expected error for same source/destination")
	}
}

func TestValidateUnauthorizedSigner(t *testing.T) {
	in := validInput()
	in.Signer = "other"
	if err := Validate(in); err == nil {
		t.Fatal("expected error for unauthorized signer")
	}
}

func TestValidateWrongNetwork(t *testing.T) {
	_ = os.Setenv("MIOS_ALLOW_MAINNET", "")
	in := validInput()
	in.Network = "solana-mainnet"
	if err := Validate(in); err == nil {
		t.Fatal("expected error for mainnet without override")
	}
}

func TestValidateMissingFeePayer(t *testing.T) {
	in := validInput()
	in.FeePayer = ""
	if err := Validate(in); err == nil {
		t.Fatal("expected error for missing fee payer")
	}
}

func TestValidateSimulationFailure(t *testing.T) {
	in := validInput()
	in.Simulation = false
	if err := Validate(in); err == nil {
		t.Fatal("expected error for missing simulation")
	}
}

func TestValidateInvalidEvidence(t *testing.T) {
	in := validInput()
	in.Evidence = false
	if err := Validate(in); err == nil {
		t.Fatal("expected error for invalid evidence")
	}
}

func TestValidateWrongTreasury(t *testing.T) {
	in := validInput()
	in.Treasury = "other"
	if err := Validate(in); err == nil {
		t.Fatal("expected error for wrong treasury")
	}
}

func TestValidateInsufficientFunds(t *testing.T) {
	in := validInput()
	in.Balance = 1
	if err := Validate(in); err == nil {
		t.Fatal("expected error for insufficient balance")
	}
}
