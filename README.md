# MIOS Platform

MIOS (Model is the Operating System), kanıta dayalı (proof-only) koordinasyon platformudur. Solana ve EVM blokzincirleriyle entegre, çok aşamalı onay (multi-sig), CFEL evidence ve güvenli RPC protokollerini temel alır.

## Özellikler

- **Proof-Only Verification**: On-chain kanıt olmadan `VERIFIED` statüsü verilmez.
- **Solana Execution**: Build → Sign → Simulate → Broadcast → Finalized → Independent Verification → CFEL.
- **Squads Multisig Governance**: P0/P1/P2 proposal/approval akışı.
- **CFEL Evidence**: Kanıtlanmış işlemler `evidence/` altında hash zinciriyle saklanır.
- **API Panel**: `mios-server` ile `/api/health`, `/api/tasks`, `/api/panels`, `/api/wallets`, `/api/trading/*` endpointleri.
- **ChatMIOS Web Arayüzü**: `web/` altında statik panel, `chatmios.fun` üzerinden erişilebilir.

## Gereksinimler

- Go 1.26+
- Node.js 20+ (isteğe bağlı, web arayüzü için)
- `make` (isteğe bağlı)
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
go build -o mios-server-production.exe ./cmd/mios-server
go build -o mios.exe ./cmd/mios
```

## Test

```bash
make test
# veya
go test ./...
npm test        # mios-platform/web
```

## Çalıştırma

```bash
make run
# veya
go run ./cmd/mios-server
```

Varsayılan port `8080`dir. `chatmios.fun` Cloudflare Tunnel ile `localhost:8080`e yönlendirilir.

## API Endpointleri

| Endpoint | Metot | Açıklama |
|---|---|---|
| `/api/health` | GET | Sunucu durumu |
| `/api/tasks` | GET/POST | Görev listele / oluştur |
| `/api/panels` | GET | Panel durum matrisi |
| `/api/panels/not-verified` | GET | `VERIFIED` olmayan paneller |
| `/api/wallets` | GET | Cüzdan kayıtları (internal ledger) |
| `/api/trading/status` | GET | Trading motoru durumu |
| `/api/trading/start` | POST | Trading başlat |
| `/api/trading/stop` | POST | Trading durdur |
| `/api/trading/quote` | GET/POST | Swap quote |

## Güvenlik ve Kanıt Prensipleri

- Private key, seed phrase ve secret asla repoya commitlenmez.
- `.env`, `*.keypair`, `keypairs/`, `node_modules/` `.gitignore` içindedir.
- `MIOS_ALLOW_MAINNET=1` ayarlanmadan mainnet RPC kullanılamaz.
- `VERIFIED` etiketi yalnızca `evidence/` altındaki gerçek on-chain kanıtlara verilir.

## Eksikler ve Yol Haritası

- **P0**: Private Solana RPC, gerçek VAULT adres/mint, EVM RPC.
- **P1**: `internal/payment` paketi, EVM gateway implementasyonu.
- **P2**: `mucizework.com`, `web6xis.com`, `dijitalparsel.*`, `mucizexis.*` domainlerine ayrı origin deploy.

## Lisans

MIT — detaylar için `LICENSE` dosyasına bakın.
