# MIOS Evidence ve CFEL Doğrulama

## Evidence

Bir Solana transaction’ı `internal/verification/state.go` içinde şu durumlardan geçirilir:

| Durum | Koşul |
|-------|-------|
| `OBSERVED` | RPC’de görüldü, henüz başka bir kanıt yok |
| `PENDING` | Bekleme durumunda |
| `FINALIZED` | `Commitment=Finalized` commitment kanıtı var |
| `VERIFIED` | `FINALIZED` ve transaction `meta.Err == null` |
| `LOCKED` | CFEL kaydı oluşturuldu |

`verification.FromSolanaTransaction(signature, slot, finalized, success)` bu durumu kanıta dayalı olarak üretir; env veya varsayılan değerler ile `VERIFIED` yapmaz.

## CFEL (Canonical Forensic Evidence Ledger)

`internal/cfel/record.go`, `verification.Evidence` nesnesini JSON olarak hash’leyip `RecordHash` üretir:

```go
sum := sha256.Sum256(rawEvidenceJSON)
RecordHash = hex(sum[:])
```

`cfel.Record` alanları:

- `evidenceId` — evidence’in ID’si
- `truth` — orijinal referans (signature)
- `recordHash` — evidence JSON’ının SHA-256 hash’i
- `locked` — true (kayıt sabitlenmiş)

## Doğrulama Adımları

1. `mios <signature>` veya `MIOS_TX_SIGNATURE` ile transaction okunur.
2. `pipeline.VerifySolanaTransaction(inspection)` evidence ve CFEL kaydı üretir.
3. Çıktı:
   - `evidence.ID`
   - `evidence.State`
   - `evidence.Hash`
   - `cfel.RecordHash`
   - `cfel.Locked`

Gerçek finalized durumu yalnızca RPC yanıtından türetilir; `FINALIZED` veya `VERIFIED` etiketleri bu koşullara bağlıdır.
