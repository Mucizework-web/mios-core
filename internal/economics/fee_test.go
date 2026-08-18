package economics

import "testing"

func TestCalculateFee(t *testing.T) {
	quote, err := CalculateFee(1000000, 25)
	if err != nil {
		t.Fatal(err)
	}

	if quote.FeeAmount != 2500 {
		t.Fatalf("expected fee 2500, got %d", quote.FeeAmount)
	}

	if quote.NetAmount != 997500 {
		t.Fatalf("expected net 997500, got %d", quote.NetAmount)
	}
}

func TestCalculateFeeRejectsInvalidBasisPoints(t *testing.T) {
	if _, err := CalculateFee(1000, 10001); err == nil {
		t.Fatal("expected invalid basis points error")
	}
}
