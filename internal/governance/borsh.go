package governance

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/gagliardetto/solana-go"
)

type borshReader struct {
	buf []byte
	pos int
}

func (r *borshReader) ReadU8() (uint8, error) {
	if r.pos >= len(r.buf) {
		return 0, fmt.Errorf("unexpected end of buffer at %d", r.pos)
	}
	v := r.buf[r.pos]
	r.pos++
	return v, nil
}

func (r *borshReader) ReadU16() (uint16, error) {
	if r.pos+2 > len(r.buf) {
		return 0, fmt.Errorf("unexpected end of buffer reading u16 at %d", r.pos)
	}
	v := binary.LittleEndian.Uint16(r.buf[r.pos : r.pos+2])
	r.pos += 2
	return v, nil
}

func (r *borshReader) ReadPublicKey() (solana.PublicKey, error) {
	if r.pos+32 > len(r.buf) {
		return solana.PublicKey{}, fmt.Errorf("unexpected end of buffer reading pubkey at %d", r.pos)
	}
	var pk solana.PublicKey
	copy(pk[:], r.buf[r.pos:r.pos+32])
	r.pos += 32
	return pk, nil
}

// BorshWriter, minimal Borsh serileştirme için kullanılır.
// Sadece Squads V2 IDL'de gerekli tipleri destekler.
type BorshWriter struct {
	buf []byte
}

func NewBorshWriter() *BorshWriter {
	return &BorshWriter{}
}

func (w *BorshWriter) Bytes() []byte {
	return w.buf
}

func (w *BorshWriter) WriteU8(v uint8) {
	w.buf = append(w.buf, v)
}

func (w *BorshWriter) WriteBool(v bool) {
	if v {
		w.WriteU8(1)
	} else {
		w.WriteU8(0)
	}
}

func (w *BorshWriter) WriteU16(v uint16) {
	b := make([]byte, 2)
	binary.LittleEndian.PutUint16(b, v)
	w.buf = append(w.buf, b...)
}

func (w *BorshWriter) WriteU32(v uint32) {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, v)
	w.buf = append(w.buf, b...)
}

func (w *BorshWriter) WriteU64(v uint64) {
	b := make([]byte, 8)
	binary.LittleEndian.PutUint64(b, v)
	w.buf = append(w.buf, b...)
}

func (w *BorshWriter) WritePublicKey(pk solana.PublicKey) {
	w.buf = append(w.buf, pk[:]...)
}

func (w *BorshWriter) WritePublicKeys(pks []solana.PublicKey) {
	w.WriteU32(uint32(len(pks)))
	for _, pk := range pks {
		w.WritePublicKey(pk)
	}
}

func (w *BorshWriter) WriteSmallPublicKeys(pks []solana.PublicKey) {
	w.WriteU8(uint8(len(pks)))
	for _, pk := range pks {
		w.WritePublicKey(pk)
	}
}

func (w *BorshWriter) WriteBytes(b []byte) {
	w.WriteU32(uint32(len(b)))
	w.buf = append(w.buf, b...)
}

func (w *BorshWriter) WriteU8Slice(v []uint8) {
	w.WriteU32(uint32(len(v)))
	w.buf = append(w.buf, v...)
}

// WriteSmallU8Vec, `SmallVec<u8, u8>` olarak tek byte uzunluk prefix'i ile
// u8 slice yazar. Squads V4 VaultTransactionMessage ve CompiledInstruction
// içinde kullanılır.
func (w *BorshWriter) WriteSmallU8Vec(v []uint8) {
	w.WriteU8(uint8(len(v)))
	w.buf = append(w.buf, v...)
}

// WriteSmallU16Bytes, `SmallVec<u16, u8>` olarak iki byte uzunluk prefix'i
// ile byte slice yazar. Squads V4 CompiledInstruction.data için kullanılır.
func (w *BorshWriter) WriteSmallU16Bytes(b []byte) {
	w.WriteU16(uint16(len(b)))
	w.buf = append(w.buf, b...)
}

func (w *BorshWriter) WriteOptionPublicKey(pk *solana.PublicKey) {
	if pk == nil {
		w.WriteU8(0)
		return
	}
	w.WriteU8(1)
	w.WritePublicKey(*pk)
}

func (w *BorshWriter) WriteOptionString(s *string) {
	if s == nil {
		w.WriteU8(0)
		return
	}
	w.WriteU8(1)
	w.WriteString(*s)
}

func (w *BorshWriter) WriteString(s string) {
	// Borsh string: u32 length + bytes.
	w.WriteU32(uint32(len(s)))
	w.buf = append(w.buf, []byte(s)...)
}

func (w *BorshWriter) WriteVecBytes(items [][]byte) {
	w.WriteU32(uint32(len(items)))
	for _, it := range items {
		w.buf = append(w.buf, it...)
	}
}

func (w *BorshWriter) WriteVecLen(n int) {
	w.WriteU32(uint32(n))
}

// SerializeMultisigCreateArgsV2, `MultisigCreateArgsV2` struct'ını
// Borsh ile serileştirir. IDL alanı sırasına göre:
//   configAuthority: Option<Pubkey>
//   threshold: u16
//   members: Vec<Member>
//   timeLock: u32
//   rentCollector: Option<Pubkey>
//   memo: Option<string>
func SerializeMultisigCreateArgsV2(
	configAuthority *solana.PublicKey,
	threshold uint16,
	members []Member,
	timeLock uint32,
	rentCollector *solana.PublicKey,
	memo *string,
) ([]byte, error) {
	w := NewBorshWriter()
	w.WriteOptionPublicKey(configAuthority)
	w.WriteU16(threshold)
	w.WriteU32(uint32(len(members)))
	for _, m := range members {
		w.WritePublicKey(m.Key)
		w.WriteU8(m.Permissions)
	}
	w.WriteU32(timeLock)
	w.WriteOptionPublicKey(rentCollector)
	w.WriteOptionString(memo)
	return w.Bytes(), nil
}

// SerializeProposalCreateArgs, `ProposalCreateArgs` struct'ını Borsh ile
// serileştirir.
func SerializeProposalCreateArgs(transactionIndex uint64, draft bool) []byte {
	w := NewBorshWriter()
	w.WriteU64(transactionIndex)
	w.WriteBool(draft)
	return w.Bytes()
}

// SerializeProposalVoteArgs, `ProposalVoteArgs` struct'ını Borsh ile
// serileştirir.
func SerializeProposalVoteArgs(memo *string) []byte {
	w := NewBorshWriter()
	w.WriteOptionString(memo)
	return w.Bytes()
}

// MultisigCompiledInstruction, Squads V4 vault transaction message'ındaki
// tek bir instruction'ı temsil eder.
type MultisigCompiledInstruction struct {
	ProgramIdIndex uint8
	AccountIndexes []uint8
	Data           []byte
}

// MultisigMessageAddressTableLookup, address lookup table girdisidir.
type MultisigMessageAddressTableLookup struct {
	AccountKey       solana.PublicKey
	WritableIndexes  []uint8
	ReadonlyIndexes  []uint8
}

// SerializeVaultTransactionMessage, Squads V4 `VaultTransactionMessage`
// struct'ını serileştirir. Squads V4 `SmallVec<u8, T>` kullanır; yani
// iç vektörlerin uzunluğu tek u8 byte ile yazılır.
func SerializeVaultTransactionMessage(
	numSigners uint8,
	numWritableSigners uint8,
	numWritableNonSigners uint8,
	accountKeys []solana.PublicKey,
	instructions []MultisigCompiledInstruction,
	addressTableLookups []MultisigMessageAddressTableLookup,
) []byte {
	w := NewBorshWriter()
	w.WriteU8(numSigners)
	w.WriteU8(numWritableSigners)
	w.WriteU8(numWritableNonSigners)
	w.WriteSmallPublicKeys(accountKeys)
	w.WriteU8(uint8(len(instructions)))
	for _, ix := range instructions {
		w.WriteU8(ix.ProgramIdIndex)
		w.WriteSmallU8Vec(ix.AccountIndexes)
		w.WriteSmallU16Bytes(ix.Data)
	}
	w.WriteU8(uint8(len(addressTableLookups)))
	for _, lu := range addressTableLookups {
		w.WritePublicKey(lu.AccountKey)
		w.WriteSmallU8Vec(lu.WritableIndexes)
		w.WriteSmallU8Vec(lu.ReadonlyIndexes)
	}
	return w.Bytes()
}

// DeserializeVaultTransactionMessage, Squads V4 `VaultTransactionMessage`
// byte'larını çözer (SmallVec<u8, T> encoding).
func DeserializeVaultTransactionMessage(data []byte) (numSigners, numWritableSigners, numWritableNonSigners uint8, accountKeys []solana.PublicKey, instructions []MultisigCompiledInstruction, addressTableLookups []MultisigMessageAddressTableLookup, err error) {
	r := &borshReader{buf: data}

	numSigners, err = r.ReadU8()
	if err != nil {
		return 0, 0, 0, nil, nil, nil, fmt.Errorf("numSigners: %w", err)
	}
	numWritableSigners, err = r.ReadU8()
	if err != nil {
		return 0, 0, 0, nil, nil, nil, fmt.Errorf("numWritableSigners: %w", err)
	}
	numWritableNonSigners, err = r.ReadU8()
	if err != nil {
		return 0, 0, 0, nil, nil, nil, fmt.Errorf("numWritableNonSigners: %w", err)
	}

	n, err := r.ReadU8()
	if err != nil {
		return 0, 0, 0, nil, nil, nil, fmt.Errorf("accountKeys count: %w", err)
	}
	accountKeys = make([]solana.PublicKey, n)
	for i := range accountKeys {
		pk, err := r.ReadPublicKey()
		if err != nil {
			return 0, 0, 0, nil, nil, nil, fmt.Errorf("accountKey %d: %w", i, err)
		}
		accountKeys[i] = pk
	}

	ixCount, err := r.ReadU8()
	if err != nil {
		return 0, 0, 0, nil, nil, nil, fmt.Errorf("instruction count: %w", err)
	}
	instructions = make([]MultisigCompiledInstruction, ixCount)
	for i := range instructions {
		programID, err := r.ReadU8()
		if err != nil {
			return 0, 0, 0, nil, nil, nil, fmt.Errorf("ix %d programId: %w", i, err)
		}
		accLen, err := r.ReadU8()
		if err != nil {
			return 0, 0, 0, nil, nil, nil, fmt.Errorf("ix %d accountIndexes len: %w", i, err)
		}
		accIdx := make([]uint8, accLen)
		for j := range accIdx {
			v, err := r.ReadU8()
			if err != nil {
				return 0, 0, 0, nil, nil, nil, fmt.Errorf("ix %d accountIndex %d: %w", i, j, err)
			}
			accIdx[j] = v
		}
		dataLen, err := r.ReadU16()
		if err != nil {
			return 0, 0, 0, nil, nil, nil, fmt.Errorf("ix %d data len: %w", i, err)
		}
		dataBytes := make([]byte, dataLen)
		for j := range dataBytes {
			v, err := r.ReadU8()
			if err != nil {
				return 0, 0, 0, nil, nil, nil, fmt.Errorf("ix %d data %d: %w", i, j, err)
			}
			dataBytes[j] = v
		}
		instructions[i] = MultisigCompiledInstruction{
			ProgramIdIndex: programID,
			AccountIndexes: accIdx,
			Data:           dataBytes,
		}
	}

	atlCount, err := r.ReadU8()
	if err != nil {
		return 0, 0, 0, nil, nil, nil, fmt.Errorf("atl count: %w", err)
	}
	addressTableLookups = make([]MultisigMessageAddressTableLookup, atlCount)
	for i := range addressTableLookups {
		pk, err := r.ReadPublicKey()
		if err != nil {
			return 0, 0, 0, nil, nil, nil, fmt.Errorf("atl %d key: %w", i, err)
		}
		wlen, err := r.ReadU8()
		if err != nil {
			return 0, 0, 0, nil, nil, nil, fmt.Errorf("atl %d writable len: %w", i, err)
		}
		writable := make([]uint8, wlen)
		for j := range writable {
			v, err := r.ReadU8()
			if err != nil {
				return 0, 0, 0, nil, nil, nil, fmt.Errorf("atl %d writable %d: %w", i, j, err)
			}
			writable[j] = v
		}
		rlen, err := r.ReadU8()
		if err != nil {
			return 0, 0, 0, nil, nil, nil, fmt.Errorf("atl %d readonly len: %w", i, err)
		}
		readonly := make([]uint8, rlen)
		for j := range readonly {
			v, err := r.ReadU8()
			if err != nil {
				return 0, 0, 0, nil, nil, nil, fmt.Errorf("atl %d readonly %d: %w", i, j, err)
			}
			readonly[j] = v
		}
		addressTableLookups[i] = MultisigMessageAddressTableLookup{
			AccountKey:      pk,
			WritableIndexes: writable,
			ReadonlyIndexes: readonly,
		}
	}

	return numSigners, numWritableSigners, numWritableNonSigners, accountKeys, instructions, addressTableLookups, nil
}

// SerializeVaultTransactionCreateArgs, `VaultTransactionCreateArgs` için
// u8 vaultIndex + u8 ephemeralSigners + Vec<u8> transactionMessage.
func SerializeVaultTransactionCreateArgs(vaultIndex uint8, ephemeralSigners uint8, transactionMessage []byte) []byte {
	w := NewBorshWriter()
	w.WriteU8(vaultIndex)
	w.WriteU8(ephemeralSigners)
	w.WriteBytes(transactionMessage)
	return w.Bytes()
}

// RoundTripVaultTransactionMessage, serialize → deserialize → serialize
// zincirinin byte-for-byte eşitliğini doğrular.
func RoundTripVaultTransactionMessage(data []byte) (bool, []byte, []byte, error) {
	numSigners, numWritableSigners, numWritableNonSigners, accountKeys, instructions, addressTableLookups, err :=
		DeserializeVaultTransactionMessage(data)
	if err != nil {
		return false, nil, nil, err
	}
	rebuilt := SerializeVaultTransactionMessage(
		numSigners,
		numWritableSigners,
		numWritableNonSigners,
		accountKeys,
		instructions,
		addressTableLookups,
	)
	return bytes.Equal(data, rebuilt), data, rebuilt, nil
}


// ParseMultisigCreationFee, on-chain `ProgramConfig` account datasından
// `multisigCreationFee` u64 ve `treasury` pubkey'ini Borsh ile çözer.
// Anchor account discriminator (8) + authority(32) + multisigCreationFee(8) + treasury(32) + reserved(64) ...
func ParseMultisigCreationFee(data []byte) (fee uint64, treasury solana.PublicKey, err error) {
	const layoutSize = 8 + 32 + 8 + 32 + 64
	if len(data) < layoutSize {
		return 0, solana.PublicKey{}, fmt.Errorf("program config data too short: %d", len(data))
	}
	offset := 8 // anchor account discriminator
	offset += 32 // authority
	fee = binary.LittleEndian.Uint64(data[offset : offset+8])
	offset += 8
	copy(treasury[:], data[offset:offset+32])
	return fee, treasury, nil
}
