# MIOS Guvenli Konfigurasyon

## Temel Prensipler

- Secret'lar (private key, API key, RPC URL'leriniz) sadece yerel `.env` dosyasında veya merkezi `.env` dosyanızda tutulur.
- `.env` ve `.env.*` `.gitignore` icerisindedir; asla commitlenmemelidir.
- Private key path'leri `SOLANA_KEYPAIR_PATH` gibi env degiskenleriyle verilir; icerik repoya yazilmaz.

## Gerekli Degiskenler

`.env.example` dosyasini kopyalayin ve gercek degerleri girin:

```bash
cp .env.example .env
```

### RPC

- `SOLANA_RPC_URL` veya `MIOS_SOLANA_RPC` — varsayilan devnet; mainnet icin `MIOS_ALLOW_MAINNET=1` gerekir.
- `SOLANA_PRIVATE_RPC_URL` — MEV korumali private RPC (opsiyonel, onerilir).

### Imzalama

- `SOLANA_KEYPAIR_PATH` — Solana keypair JSON dosyanizin yolu. Bu dosya sadece yerel ortamınızda kalir.
- `MIOS_PRODUCTION_KEY_APPROVED=1` — production key onayi (E34 gate).

### Izleme ve Kilit

- `MIOS_IMMUTABLE_LOG=1` — degistirilemez loglama aktif.
- `MIOS_SQUADS_MEV_GUARD=enabled` — MEV korumali routing.

## Mainnet Acma Kosullari

1. Tum E34 gate'leri `PASS` olmali.
2. `MIOS_ALLOW_MAINNET=1` ayarlanmali.
3. `SOLANA_PRIVATE_RPC_URL` konfigure edilmeli.
4. Production key management onayi (`MIOS_PRODUCTION_KEY_APPROVED=1`) verilmeli.

## Dogrulama

```bash
mios status
mios payment execute --to <adres> --lamports 1000        # dry-run
mios settlement <adres> <miktar>                          # gercek (broadcast)
```
