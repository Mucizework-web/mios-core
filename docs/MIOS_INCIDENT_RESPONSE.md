# MIOS Incident Response Plan

## Kapsam

Bu dokuman, MIOS (Model is the Operating System) production ortaminda karsilasilabilecek kritik olaylar icin minimum tepki prosedurunu tanimlar. Plan, canli mainnet islemleri, RPC baglantilari, signer, broadcast, verification, settlement, CFEL ve yetkisiz islem senaryolarini kapsar.

## Amac

- Gercek kanit olmadan hicbir islemi `SUCCESS` veya `VERIFIED` olarak kabul etmemek.
- Her olayi `DETECT -> FREEZE/STOP -> EVIDENCE -> RECOVER -> VERIFY` akisinda yonetmek.
- Tepki adimlarini `internal/auditlog/log.go` hash-chain audit loguna ve `evidence/` altina kaydetmek.

## Rol ve Sorumluluklar

| Rol | Sorumluluk |
|---|---|
| Operator | Olayi tespit etme, durdurma, loglama, acil kontak |
| Multi-Sig Governance | Kritik kararlarda on-chain onay |
| Security Reviewer | Bagimsiz guvenlik degerlendirmesi ve evidence onayi |
| Treasury | Varlik hareketlerinin kontrolu ve freeze |

## Olay Turleri ve Akis

### 1. RPC Failure

- **DETECT**: `internal/blockchain/solana/gateway.go` HTTP hatasi, timeout, rate limit veya `getHealth` basarisiz.
- **FREEZE/STOP**: Yeni transaction build/sign/broadcast durdurulur. `MIOS_ALLOW_MAINNET` otomatik olarak `0` kabul edilir.
- **EVIDENCE**: Hata mesaji, RPC URL label (public/private), timestamp `internal/auditlog/log.go` ile kaydedilir.
- **RECOVER**: `internal/rpc/provider.go` uzerinden alternatif private RPC devreye alinir; `getHealth` basarili olana kadar mainnet kapali.
- **VERIFY**: `getHealth` basarili, `MIOS_ALLOW_MAINNET` manuel ve acik onayla yeniden degerlendirilir.

### 2. Signer Failure

- **DETECT**: `solana.LoadSOLPrivateKey` hatasi, `privateKey.Validate()` basarisiz, public key mismatch.
- **FREEZE/STOP**: Tum imza gerektiren islemler reddedilir. `SOLANA_KEYPAIR_PATH` env degistirilene kadar durma.
- **EVIDENCE**: Signer public key hash, hata turu, denenen yol (gizli deger degil) loglanir.
- **RECOVER**: Yetkili operator yeni keypair yolunu env'den gunceller; multi-sig onayi varsa devreye alir.
- **VERIFY**: `governance.Validate` ve `guard.Policy.Assess` ile signer yetkilendirmesi yeniden saglanir.

### 3. Broadcast Failure

- **DETECT**: `client.SendTransaction` hatasi, `signature.IsZero()`, `meta.err != nil`.
- **FREEZE/STOP**: Ayni transaction tekrar gonderilmez; `ExecuteSOLTransfer` durur.
- **EVIDENCE**: Raw transaction hash, hata mesaji, RPC label kaydedilir.
- **RECOVER**: Blockhash tazeligi ve fee payer bakiyesi kontrol edilir; yeniden build/simulate/sign yapilir.
- **VERIFY**: `VerifySOLTransaction` ile `FINALIZED` ve `meta.err == null` dogrulanir; CFEL kaydi olusturulur.

### 4. Verification Failure

- **DETECT**: `VerifySOLTransaction` timeout, `status.Err`, `tx.Meta.Err != nil`, `status.ConfirmationStatus != finalized`.
- **FREEZE/STOP**: `SUCCESS` statu verilmez; settlement `StatusFailed` olarak isaretlenir.
- **EVIDENCE**: Signature, beklenen slot, gerceklesen confirmation status loglanir.
- **RECOVER**: RPC uzerinden signature status tekrar sorgulanir; gerekirse manuel inceleme.
- **VERIFY**: `FINALIZED`, `meta.err == null`, independent `getTransaction` ve CFEL lock sarti aranir.

### 5. Settlement Failure

- **DETECT**: `settlement.Settlement` finalize edilemiyor, `BindVerification` hatasi, `TreasuryBalanceStatus` `TREASURY_UNCONFIRMED`.
- **FREEZE/STOP**: `internal/execution/payment_plan.go` ile yeni odeme plani uretilmez.
- **EVIDENCE**: Settlement ID, source/destination, amount, hata kaydedilir.
- **RECOVER**: Treasury wallet registry ve RPC account bilgisi yenilenir; gerekirse manuel onay.
- **VERIFY**: `treasury.IsConfirmedDevnetTreasury` ve `audit.Run` ile canonical readmodel gecer.

### 6. CFEL Failure

- **DETECT**: `cfel.Record.Validate()` basarisiz, hash mismatch, `Locked == false`.
- **FREEZE/STOP**: `VERIFIED` statu verilmez; panel guncellenmez.
- **EVIDENCE**: Onceki hash, beklenen hash, mevcut record JSON'u loglanir.
- **RECOVER**: `verification.Evidence` yeniden olusturulur; `internal/auditlog/log.go` ile hash-chain devam ettirilir.
- **VERIFY**: `cfel.FromEvidence` basarili, `Record.Validate` gecer, audit hash-chain bozuk degil.

### 7. Unauthorized Transaction

- **DETECT**: `guard.Policy.Assess` `DENY`, `governance.Validate` signer/fee payer mismatch, `WrongTreasury`, `InvalidDestination`.
- **FREEZE/STOP**: Transaction aninda reddedilir; `EMERGENCY_FREEZE` risk skoru tetiklenir.
- **EVIDENCE**: `RiskInput` skoru, policy, params loglanir.
- **RECOVER**: `MIOS_ALLOW_MAINNET=0`; yetkisiz signer env'den kaldirilir; multi-sig onayi beklenir.
- **VERIFY**: `audit.Run(canon)` gecer, `governance.CheckSquadsV4Readiness` READY, `RiskInput.Score() < 9`.

### 8. Unexpected Balance Change

- **DETECT**: Treasury veya vault balance, on-chain account bilgisi ile internal ledger arasinda fark.
- **FREEZE/STOP**: `MIOS_ALLOW_MAINNET=0`; odeme planlari durdurulur.
- **EVIDENCE**: On-chain balance, internal ledger balance, account address, RPC source loglanir.
- **RECOVER**: `readmodel.Discover` ile son hareketler incelenir; manuel mutabakat.
- **VERIFY**: `treasury.IsConfirmedDevnetTreasury` ve `audit.Run` ile tutarlilik saglanir.

## Iletisim

- Acil durumda operator, multi-sig governance ve security reviewer ayni anda bilgilendirilir.
- Tepki adimlari `internal/auditlog/log.go` ile immutable kaydedilir.
- Hicbir private key, seed veya secret loga veya ciktiya yazilmaz.

## Gereksinimler

- `MIOS_ALLOW_MAINNET` sadece acik operator onayi ve `E-34 = PASS` oldugunda `1` yapilabilir.
- Her olay icin `EVIDENCE` adimi atlanamaz.
- `RECOVER` ve `VERIFY` asamalari farkli kisiler tarafindan gozden gecirilir (2-Stage Approval).
