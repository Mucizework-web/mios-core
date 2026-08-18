package settlement

type Status string

const (
	StatusPlanned   Status = "PLANNED"
	StatusSubmitted Status = "SUBMITTED"
	StatusFinalized Status = "FINALIZED"
	StatusVerified  Status = "VERIFIED"
	StatusRejected  Status = "REJECTED"
)

type Settlement struct {
	ID           string `json:"id"`
	Network      string `json:"network"`
	Asset        string `json:"asset"`
	Source       string `json:"source"`
	Destination  string `json:"destination"`
	FeeRecipient string `json:"fee_recipient"`
	GrossAmount  uint64 `json:"gross_amount"`
	FeeAmount    uint64 `json:"fee_amount"`
	NetAmount    uint64 `json:"net_amount"`
	Signature    string `json:"signature,omitempty"`
	Slot         uint64 `json:"slot,omitempty"`
	Status       Status `json:"status"`
	Verified     bool   `json:"verified"`
	CFELRecordID string `json:"cfel_record_id,omitempty"`
}
