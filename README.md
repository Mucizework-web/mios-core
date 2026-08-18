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
cp .env.example .env  # veya merkezi env: C:\Users\enver\.env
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
# Mevcut P2 işlemini doğrula
MIOS_TX_SIGNATURE=<signature> SOLANA_RPC_URL=https://api.devnet.solana.com mios

# Payment dry-run
mios payment execute --to <address> --lamports 1000

# Panelleri listele
mios panel
```

## Güvenlik ve Kanıt Prensipleri

- Private key, seed phrase ve secret asla repoya commitlenmez.
- `.env`, `*.keypair`, `keypairs/`, `node_modules/` `.gitignore` içindedir.
- `MIOS_ALLOW_MAINNET=1` ayarlanmadan mainnet RPC kullanılamaz.
- `VERIFIED` etiketi yalnızca `evidence/` altındaki gerçek on-chain kanıtlara verilir.

## Eksikler ve Yol Haritası

- **P0**: Private Solana RPC, gerçek VAULT adres/mint, EVM RPC.
- **P1**: `internal/payment` paketi, EVM gateway implementasyonu.

## Lisans

MIT — detaylar için `LICENSE` dosyasına bakın.
