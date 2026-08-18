# MIOS Production Rollback Plan

## Amac

Production MIOS runtime'ini guvenli sekilde durdurmak, mevcut transaction execution'i askiya almak, signer ve RPC erisimini devre disi birakmak, pending settlement'lari korumak ve CFEL/evidence kayitlarini bozmadan restart/recovery saglamak.

## Kapsam

- `cmd/mios` CLI
- `cmd/mios-server` panel server
- `internal/blockchain/solana/execution.go` transfer pipeline
- `internal/treasury/settlement` settlement kayitlari
- `internal/cfel` evidence kayitlari
- `internal/auditlog/log.go` immutable audit log

## Rollback Tetikleyicileri

- E-34 gate'lerinden herhangi biri `PASS` degilse `MIOS_ALLOW_MAINNET=0` zorunlu.
- `guard.Policy.Assess` `DENY` veya `RiskInput.Score() >= 9` (`EMERGENCY_FREEZE`).
- RPC failure, signer failure, broadcast failure, verification failure.
- Unauthorized transaction, unexpected balance change.
- Manual operator emergency stop.

## Rollback Adimlari

### 1. Transaction Execution Durdurma

- `cmd/mios/main.go` `runPaymentExecute` icin `MIOS_ALLOW_MAINNET=0` kontrolu calistirilir.
- Yeni `payment execute` komutlari aninda `DENY` ile reddedilir.
- Mevcutta islemde olan transaction'lar finalize beklemeye alinir; yeni broadcast yapilmaz.

### 2. Runtime Stop

- `cmd/mios-server/main.go` HTTP server'i graceful shutdown yapar.
- `/api/health` endpoint `STATUS: ROLLBACK` ve `MIOS_ALLOW_MAINNET: 0` doner.
- Trading engine `Stop()` veya `Block(reason)` cagrilarak asset hareketleri durdurulur.

### 3. Signer Disable

- `SOLANA_KEYPAIR_PATH` env'si kaldirilir veya bosaltilir.
- `internal/wallet/loader.go` `LoadAll` hicbir registry donmeyene kadar signer kullanilamaz.
- `governance.Validate` signer check'i `unauthorized signer` hatasi verir.

### 4. RPC Disable

- `MIOS_SOLANA_RPC` ve `SOLANA_RPC_URL` env'si kaldirilir.
- `internal/rpc/provider.go` `Load` `NotConfigured` doner.
- `solana.Gateway` yeni cagrilar `no RPC configured` hatasi verir.

### 5. Pending Settlement Handling

- `internal/treasury/settlement` icinde `StatusSubmitted` veya `StatusPending` olan settlement'lar listelenir.
- Her pending settlement icin:
  - Signature status tekrar sorgulanir.
  - Finalized degilse `StatusFailed` isaretlenir.
  - Finalized ve `meta.err == null` ise `StatusVerified` isaretlenir; CFEL kaydi olusturulur.
  - Hicbir gercek kanit yoksa `VERIFIED` yapilmaz.

### 6. CFEL Preservation

- `evidence/` dizini yedeklenir.
- `internal/cfel/record.go` hash-chain dokunulmadan korunur.
- Yeni CFEL kaydi eklenmeyecekse `Record.Locked` zorunlu kalir.

### 7. Evidence Preservation

- `evidence/p2-cfel.json` ve diger CFEL dosyalari disariya kopyalanir.
- `internal/auditlog/log.go` dosyasi yedeklenir; hash-chain bütünlugu dogrulanir.
- `Log.Verify()` ile zincir kirigi kontrol edilir.

### 8. Restart / Recovery

- E-34 gate matrisi yeniden degerlendirilir; `internal/e34/gates.go` `Status()` `Pass` olana kadar mainnet acilmaz.
- `MIOS_ALLOW_MAINNET=1` sadece acik operator onayi ve multi-sig governance approval sonrasi set edilir.
- RPC, signer, monitoring ve guard check'leri tekrar calistirilir.
- `audit.Run(canon)` gecer ve `evidence/` yeni kanit eklendikten sonra runtime restart edilir.

## Rollback Sonrasi Kontrol Listesi

- [ ] `MIOS_ALLOW_MAINNET=0` veya `unset`
- [ ] `SOLANA_RPC_URL` ve `SOLANA_PRIVATE_RPC_URL` devre disi veya private onayli
- [ ] `SOLANA_KEYPAIR_PATH` env'si kaldirildi
- [ ] Pending settlement'lar `evidence/` altinda degerlendirildi
- [ ] `evidence/` ve audit log yedeklendi
- [ ] `internal/auditlog/log.go` hash-chain bütün
- [ ] E-34 `Status()` `Pass` degil
- [ ] Mainnet activation icin governance approval ve operational signoff kaniti mevcut

## Sorumluluklar

| Rol | Rollback Gorevi |
|---|---|
| Operator | Runtime stop, env disable, yedekleme |
| Multi-Sig Governance | Restart ve mainnet acma onayi |
| Security Reviewer | Evidence bütünlugu ve audit dogrulamasi |
| Treasury | Pending settlement ve varlik freeze |
