package governance

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/gagliardetto/solana-go"
)

func TestMultisigCreateArgsGolden(t *testing.T) {
	createKey := solana.MustPublicKeyFromBase58("EAACX7cN3PUWtsYPiRAMM1itr54v2pdvj3ADni2vJceu")
	memberB := solana.NewWallet().PublicKey()

	members := []Member{
		{Key: createKey, Permissions: 7},
		{Key: memberB, Permissions: 7},
	}

	got, err := SerializeMultisigCreateArgsV2(nil, 2, members, 0, nil, nil)
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}

	// Beklenen:
	// 0: Option<Pubkey> none
	// 1: threshold u16 LE = 2
	// 3: members u32 LE = 2
	// 7: member[0] key 32 byte
	// 39: member[0] permissions u8 = 7
	// 40: member[1] key 32 byte
	// 72: member[1] permissions u8 = 7
	// 73: timeLock u32 LE = 0
	// 77: rentCollector Option<Pubkey> none
	// 78: memo Option<string> none
	want := make([]byte, 0, 79)
	want = append(want, 0) // none
	th := make([]byte, 2)
	binary.LittleEndian.PutUint16(th, 2)
	want = append(want, th...)
	want = append(want, 2, 0, 0, 0) // len=2 u32
	want = append(want, createKey[:]...)
	want = append(want, 7)
	want = append(want, memberB[:]...)
	want = append(want, 7)
	want = append(want, 0, 0, 0, 0) // timeLock=0
	want = append(want, 0)          // rentCollector none
	want = append(want, 0)          // memo none

	if !bytes.Equal(got, want) {
		t.Fatalf("golden mismatch:\ngot:  %x\nwant: %x", got, want)
	}
}

func TestProposalCreateArgsGolden(t *testing.T) {
	got := SerializeProposalCreateArgs(42, false)
	want := make([]byte, 0, 9)
	ix := make([]byte, 8)
	binary.LittleEndian.PutUint64(ix, 42)
	want = append(want, ix...)
	want = append(want, 0) // draft=false
	if !bytes.Equal(got, want) {
		t.Fatalf("golden mismatch: got %x want %x", got, want)
	}
}

func TestProposalVoteArgsGolden(t *testing.T) {
	memo := "m1"
	got := SerializeProposalVoteArgs(&memo)
	want := []byte{1, 2, 0, 0, 0, 'm', '1'} // some(1), len=2, 'm1'
	if !bytes.Equal(got, want) {
		t.Fatalf("golden mismatch: got %x want %x", got, want)
	}
}
