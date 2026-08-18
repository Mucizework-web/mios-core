package governance

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

const jsPayloadBase64 = "AQEBA/d/if5LheHDssUYPElBNPggJs9v1CSPDoNTcgg4gWw9CWPHYRJJhETi7lPjvZ8nNT3cmy1fy/MhQ5jYJ7wiiE0AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAECAgABDAACAAAAAQAAAAAAAAAA"

func TestVaultTransactionMessageRoundTrip(t *testing.T) {
	data, err := base64.StdEncoding.DecodeString(jsPayloadBase64)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	eq, original, rebuilt, err := RoundTripVaultTransactionMessage(data)
	if err != nil {
		t.Fatalf("round trip: %v", err)
	}

	if !eq {
		t.Fatalf("round trip mismatch:\n orig: %x\n rebuilt: %x", original, rebuilt)
	}

	_ = data
}

func TestVaultTransactionMessageDebug(t *testing.T) {
	data, err := base64.StdEncoding.DecodeString(jsPayloadBase64)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	numSigners, numWritableSigners, numWritableNonSigners, accountKeys, instructions, addressTableLookups, err :=
		DeserializeVaultTransactionMessage(data)
	if err != nil {
		t.Fatalf("deserialize: %v", err)
	}

	var first16 []string
	for i := 0; i < 16 && i < len(data); i++ {
		first16 = append(first16, fmt.Sprintf("%02x", data[i]))
	}

	sha := sha256.Sum256(data)

	t.Logf("--- VaultTransactionMessage Debug ---")
	t.Logf("total byte length: %d", len(data))
	t.Logf("first 16 bytes: %s", strings.Join(first16, " "))
	t.Logf("numSigners: %d", numSigners)
	t.Logf("numWritableSigners: %d", numWritableSigners)
	t.Logf("numWritableNonSigners: %d", numWritableNonSigners)
	t.Logf("accountKeys Vec length: %d", len(accountKeys))
	for i, pk := range accountKeys {
		t.Logf("  accountKey[%d]: %s", i, pk.String())
	}
	t.Logf("instruction count: %d", len(instructions))
	for i, ix := range instructions {
		t.Logf("  instruction[%d] programIdIndex: %d", i, ix.ProgramIdIndex)
		t.Logf("  instruction[%d] accountIndexes length: %d (%v)", i, len(ix.AccountIndexes), ix.AccountIndexes)
		t.Logf("  instruction[%d] data length: %d", i, len(ix.Data))
	}
	t.Logf("addressTableLookup count: %d", len(addressTableLookups))
	t.Logf("remaining bytes: %d", 0)
	t.Logf("SHA256: %x", sha[:])
	t.Logf("base64: %s", jsPayloadBase64)

	// Vault PDA ve destination arama
	vaultPda := "Hf8Vred6ywgGPz6AqDirESo1bweHHJt4A8XoRdQ8igGc"
	to := "dev2JBjyB5CshoGsiJCwzdmJYiEUwAXMdqDR7txoFBJ"
	for i, pk := range accountKeys {
		s := pk.String()
		if s == vaultPda {
			t.Logf("Vault PDA found at index: %d", i)
		}
		if s == to {
			t.Logf("dev2JB... found at index: %d", i)
		}
	}

	// instruction data detay
	if len(instructions) > 0 {
		t.Logf("instruction[0] data hex: %x", instructions[0].Data)
	}
}

func TestVaultTransactionMessageCanonicalReproduce(t *testing.T) {
	// JS payload'ını çöz, sonra yeniden serializasyonla aynı byte'ları üret.
	data, _ := base64.StdEncoding.DecodeString(jsPayloadBase64)
	numSigners, numWritableSigners, numWritableNonSigners, accountKeys, instructions, addressTableLookups, _ :=
		DeserializeVaultTransactionMessage(data)
	rebuilt := SerializeVaultTransactionMessage(
		numSigners,
		numWritableSigners,
		numWritableNonSigners,
		accountKeys,
		instructions,
		addressTableLookups,
	)
	if !bytes.Equal(data, rebuilt) {
		t.Fatalf("canonical reproduce mismatch")
	}
}
