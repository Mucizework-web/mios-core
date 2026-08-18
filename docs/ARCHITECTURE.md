# MIOS Mimarisi

## Katmanlar

MIOS, kanıta dayalı (proof-only) bir koordinasyon çekirdeğidir. Aşağıdaki katmanlardan oluşur:

### 1. CLI / Girdi Katmanı

`cmd/mios/main.go`, kullanıcı komutlarını ayrıştırır ve ilgili işlem katmanına yönlendirir. Temel komutlar:

- `mios status` — sistem sağlığı
- `mios settlement <destination> <amount>` — imzalı settlement
- `mios payment execute --to <a> --lamports <n>` — dry-run veya broadcast
- `mios health` — sağlık snapshot’ı

### 2. Blockchain Adaptörü

`internal/blockchain/solana/`, Solana RPC ve transaction lifecycle için tek sorumlu gateway’tir:

- `BuildSOLTransfer`
- `SignSOLTransfer`
- `SimulateSOLTransfer`
- `BroadcastSOLTransfer`
- `VerifySOLTransaction` — gerçek `finalized` RPC kanıtı bekler

### 3. Evidence ve CFEL

`internal/verification/` ve `internal/cfel/`, on-chain kanıtları hash zinciriyle kaydeder. `FINALIZED` ve `VERIFIED` ayrımı nettir:

- `OBSERVED` → RPC’de görüldü
- `FINALIZED` → `finalized` commitment kanıtlandı
- `VERIFIED` → `finalized` ve `meta.err == null`
- `LOCKED` → CFEL kaydı oluşturuldu ve hash zincirine eklendi

### 4. Ekonomi ve Readmodel

`internal/economics/`, `internal/readmodel/`, on-chain verilerden izlenebilir ve denetlenebilir bir ekonomik tablo üretir. Fake bakiye veya fake treasury attribution kullanılmaz.

### 5. E-34 Readiness ve Governance

`internal/e34/`, mainnet açılış için kanıt tabanlı gate’leri yönetir. Tek başına env değişkeni `PASS` kabul edilmez; her gate için canlı kanıt gerekir.

## Güvenlik İlkeleri

- Private key ve seed phrase asla repoya veya loga yazılmaz.
- `.env`, `*.keypair`, `keypairs/`, `.config/solana/` `.gitignore` içindedir.
- `MIOS_ALLOW_MAINNET=1` olmadan mainnet RPC’ye bağlanılamaz.
