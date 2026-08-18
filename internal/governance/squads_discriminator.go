package governance

import (
	"crypto/sha256"
	"fmt"
)

// AnchorInstructionDiscriminator, bir Anchor instruction adının ilk 8
// byte'ını döner. Kaynak: Anchor discriminator = sha256("global:<name>")[..8]
func AnchorInstructionDiscriminator(name string) []byte {
	h := sha256.Sum256([]byte("global:" + name))
	return h[:8]
}

// MultisigCreateV2Discriminator, `multisig_create_v2` instruction'ının
// discriminator'ıdır.
func MultisigCreateV2Discriminator() []byte {
	return AnchorInstructionDiscriminator("multisig_create_v2")
}

func ProposalCreateDiscriminator() []byte { return AnchorInstructionDiscriminator("proposal_create") }
func ProposalApproveDiscriminator() []byte { return AnchorInstructionDiscriminator("proposal_approve") }
func VaultTransactionCreateDiscriminator() []byte {
	return AnchorInstructionDiscriminator("vault_transaction_create")
}
func VaultTransactionExecuteDiscriminator() []byte {
	return AnchorInstructionDiscriminator("vault_transaction_execute")
}

// DiscriminatorHex, bir discriminator'ı hex string olarak döner.
func DiscriminatorHex(disc []byte) string {
	return fmt.Sprintf("%x", disc)
}
