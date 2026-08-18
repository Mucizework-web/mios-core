package governance

import (
	"fmt"
	"testing"
)

func TestMultisigCreateV2Discriminator(t *testing.T) {
	disc := MultisigCreateV2Discriminator()
	if len(disc) != 8 {
		t.Fatalf("expected 8 bytes, got %d", len(disc))
	}
	hex := DiscriminatorHex(disc)
	if hex == "" {
		t.Fatal("discriminator hex empty")
	}
	fmt.Printf("multisig_create_v2 discriminator: %s\n", hex)
}
