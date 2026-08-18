# MIOS Settlement Yaşam Döngüsü

Bir MIOS settlement işlemi aşağıdaki sıralı aşamalardan geçer. Her aşama bir sonrakine "geçiş izni" verir; başarısızlık durumunda pipeline durur.

## 1. READY

- Hedef adres (`to`) ve miktar (`lamports`) doğrulanır.
- `SOLANA_KEYPAIR_PATH` üzerinden imzalayıcı yüklenir.
- `MIOS_ALLOW_MAINNET` ve RPC ağı kontrol edilir.
- Fee payer bakiyesi `ValidateSOLFeePayer` ile RPC üzerinden onaylanır.

## 2. BUILD

`BuildSOLTransfer`, system program transfer instruction’ı oluşturur ve recent blockhash ile transaction’a sarar.

## 3. SIGN

`SignSOLTransfer`, yüklenen private key ile transaction’ı imzalar. Imzalayıcı public key’i `From` alanıyla eşleşmiyorsa reddeder.

## 4. SIMULATE

`SimulateSOLTransfer`, `SigVerify=true` ve `Commitment=Finalized` ile RPC’ye gönderir. Hata varsa `SIMULATION REJECTED` döner; canlı para gönderilmez.

## 5. BROADCAST

Imzalı transaction `SendTransaction` ile ağa gönderilir. RPC yanıtında signature alınır.

## 6. CONFIRMED

Signature durumu `GetSignatureStatuses` ile sorgulanır. `confirmed` veya `finalized` olana kadar beklenir.

## 7. FINALIZED

`VerifySOLTransaction`, `GetTransaction` ile `Commitment=Finalized` okur. `meta.err == null` olmalı; aksi halde `EXECUTION FAILED`.

## 8. VERIFIED

`verification.FromSolanaTransaction` ile evidence `VERIFIED` durumuna geçer.

## 9. CFEL LOCKED

`cfel.FromEvidence` evidence’i hash’leyerek `RecordHash` üretir ve `locked=true` ile CFEL kaydına dönüştürür.

## 10. RECEIPT

`evidence/receipt-<signature>.json` dosyasına yazılır. Receipt şunları içerir:

- `signature`
- `source`
- `destination`
- `amount_lamports`
- `slot`
- `confirmation_status`
- `finalized`
- `evidence_id`
- `evidence_path`
- `cfel_record_hash`
- `cfel_locked`
- `timestamp`

## Durum Ayrımı

- **READY**: adres ve imzalayıcı geçerli
- **CONFIRMED**: RPC’de onaylanmış ancak henüz finalized olmayabilir
- **FINALIZED**: `GetTransaction` + `CommitmentFinalized` başarılı
- **VERIFIED**: finalized ve `meta.err == null`
- **CFEL LOCKED**: evidence hash zincirine kaydedildi
