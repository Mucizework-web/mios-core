# MIOS Customer Demo — Real Solana Devnet Settlement

## Demo Akışı

1. **Treasury**
   - Adres: `EAACX7cN3PUWtsYPiRAMM1itr54v2pdvj3ADni2vJceu`
   - Network: `solana-devnet`
   - Source: `SOLANA_RPC + INTERNAL_LEDGER`

2. **Multisig**
   - PDA: `2WpBTSGMY2cBf7y5fKHhtNBGTpcyw3arvRwdxmLKxu9X`
   - Threshold: `2`
   - Members: `EAAC`, `65q8TcKpTMjzNAyFF8RckHEHsqvPTMgKqmDAqHCdHZSj`

3. **Proposal**
   - PDA: `GhtHLdJPDSJciaj1zbHfiwBx3zT8RSL3pRhZQCd1qFPa`
   - Status: `Approved`

4. **Approval 2/2**
   - Member A: `EAAC`
   - Member B: `65q8TcKp...`

5. **VaultTransactionExecute**
   - Signature: `3eBcgXxWqVBuUcBpDfzMJSEDy8J91dWdZscyFDyAJDDbXZtVc4HSCqtvsrXHJ1FYYdSxwfmLCW3P4Kp6ucv32ccD`
   - Slot: `483544372`

6. **Finalized**
   - `confirmationStatus: finalized`
   - `meta.err: null`

7. **Destination Proof**
   - Destination: `65q8TcKpTMjzNAyFF8RckHEHsqvPTMgKqmDAqHCdHZSj`
   - Pre: `890,880` lamport
   - Post: `890,881` lamport
   - Delta: `+1` lamport

8. **Independent RPC Cross-Check**
   - `getSignatureStatuses`
   - `getTransaction`
   - `getBalance(destination)`
   - `getBalance(vault)`

9. **CFEL LOCKED**
   - Evidence ID: `SOL-483544372`
   - File: `evidence/p2-cfel.json`
   - Hash: `72beb50d...6213f8`
   - Locked: `true`

10. **Audit**
    - Hash-chain `internal/auditlog` testleri PASS

11. **MQI / Economics**
    - `Economics / MQI` paneli VERIFIED

12. **Panels**
    - CLI: `go run ./cmd/mios panel`
    - Web: `http://localhost:8080`

## Kısıtlar

- **Network:** `Solana Devnet`
- **Mainnet:** `BLOCKED`
- **E-33:** `PASS`
- **E-34:** `BLOCKED`

## Not

Demo hiçbir mock transaction kullanmaz. Gösterilen P2, gerçek Solana Devnet üzerinde çalıştırılmış ve `finalized + meta.err == null` ile doğrulanmıştır.
