package economics

import "fmt"

type FeeQuote struct {
	GrossAmount uint64 `json:"gross_amount"`
	FeeAmount   uint64 `json:"fee_amount"`
	NetAmount   uint64 `json:"net_amount"`
	BasisPoints uint64 `json:"basis_points"`
	Asset       string `json:"asset"`
	Network     string `json:"network"`
}

func CalculateFee(amount uint64, basisPoints uint64) (FeeQuote, error) {
	if amount == 0 {
		return FeeQuote{}, fmt.Errorf("amount must be greater than zero")
	}

	if basisPoints > 10000 {
		return FeeQuote{}, fmt.Errorf("basis points cannot exceed 10000")
	}

	fee := (amount * basisPoints) / 10000

	if fee >= amount {
		return FeeQuote{}, fmt.Errorf("fee must be lower than gross amount")
	}

	return FeeQuote{
		GrossAmount: amount,
		FeeAmount:   fee,
		NetAmount:   amount - fee,
		BasisPoints: basisPoints,
	}, nil
}
