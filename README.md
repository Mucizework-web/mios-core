# MIOS Platform

MIOS (Model is the Operating System), kanıta dayalı (proof-only) koordinasyon platformudur. Solana ve EVM blokzincirleriyle entegre, çok aşamalı onay (multi-sig), CFEL evidence ve güvenli RPC protokollerini temel alır.

## Özellikler

- **Proof-Only Verification**: On-chain kanıt olmadan `VERIFIED` statüsü verilmez.
- **Solana Execution**: Build → Sign → Simulate → Broadcast → Finalized → Independent Verification → CFEL.
- **Squads Multisig Governance**: P0/P1/P2 proposal/approval akışı.
- **CFEL Evidence**: Kanıtlanmış işlemler `evidence/` altında hash zinciriyle saklanır.
- **CLI / Terminal**: `mios` komut satırı arayüzü ile ekonomi, readmodel, audit, discover, squads, payment execute işlemleri.

## Gereksinimler

- Go 1.26+
- Solana CLI keypair (işlem imzalama için, `.config/solana/`)

## Kurulum

```bash
cd mios-platform
cp .env.example .env   # gercek degerleri girin; .env asla repoya commitlenmez
go mod download
```

## Build

```bash
make build
# veya
go build -o mios.exe ./cmd/mios
```

## Test

```bash
make test
# veya
go test ./...
```

## CLI Kullanımı

```bash
# Sistem sagligi ve bilesen durumu
mios status

# Mevcut P2 işlemini doğrula
MIOS_TX_SIGNATURE=<signature> SOLANA_RPC_URL=https://api.devnet.solana.com mios

# Settlement dry-run (broadcast yok)
mios payment execute --to <address> --lamports 1000

# Gercek settlement; imzalama ve broadcast calistirir, nihai receipt uretir
mios settlement <destination> <amount>

# Panelleri listele
mios panel
```

## Güvenlik ve Kanıt Prensipleri

- Private key, seed phrase ve secret asla repoya commitlenmez.
- `.env`, `*.keypair`, `keypairs/`, `node_modules/` `.gitignore` içindedir.
- `MIOS_ALLOW_MAINNET=1` ayarlanmadan mainnet RPC kullanılamaz.
- `VERIFIED` etiketi yalnızca `evidence/` altındaki gerçek on-chain kanıtlara verilir.

## Eksikler ve Yol Haritası

- **P0**: Private Solana RPC, gerçek VAULT adres/mint, EVM RPC, production key management.
- **P1**: `internal/payment` paketi, EVM gateway implementasyonu, monitoring stack.
- **P2**: Mainnet security review, governance approval, operational signoff, incident response plan, rollback plan.

Gercek mainnet activation icin `docs/MIOS_E34_READINESS.md` icerisindeki 12 gate tamami `PASS` olmalidir. Mevcut durumda yalnizca **E34-11 EVIDENCE_RETENTION** PASS'tir; diger gate'ler `BLOCKED` veya `NOT_CONFIGURED`'dir. `internal/e34/gates.go` tek basina env degiskenini `PASS` olarak kabul etmez.

## Lisans

MIT — detaylar için `LICENSE` dosyasına bakın.
