import hashlib
import json
import time
from datetime import datetime
from pathlib import Path

LEDGER_FILE = Path(__file__).resolve().parent / "cfel_ledger.json"


class CFELLedger:
    def __init__(self):
        if LEDGER_FILE.exists():
            try:
                self.events = json.loads(
                    LEDGER_FILE.read_text(encoding="utf-8")
                )
            except Exception:
                self.events = []
        else:
            self.events = []

    def _hash(self, event):
        payload = json.dumps(
            event,
            sort_keys=True,
            separators=(",", ":"),
        ).encode()
        return hashlib.sha256(payload).hexdigest()

    def add_settlement(self, evidence_path: str):
        raise ValueError(
            "RAW_EVIDENCE_SETTLEMENT_FORBIDDEN: "
            "use add_authenticated_settlement(result)"
        )

    def add_authenticated_settlement(self, result):
        required = [
            "signature",
            "slot",
            "block_time",
            "status",
            "meta_err",
            "finalized",
            "g10_usdc_transfer",
            "g11_canonical_mint",
            "g12_treasury_ata",
            "g13_amount_sufficient",
            "mint",
            "destination_ata",
            "amount",
            "verification_source",
        ]

        for field in required:
            if not hasattr(result, field):
                raise ValueError(
                    f"AUTHENTICATED_RESULT_FIELD_MISSING: {field}"
                )

        if result.verification_source != "RPC_VERIFIER":
            raise ValueError("INVALID_VERIFICATION_SOURCE")

        if result.finalized is not True:
            raise ValueError("NOT_FINALIZED")

        if result.meta_err is not None:
            raise ValueError("RPC_TRANSACTION_ERROR")

        if result.g10_usdc_transfer is not True:
            raise ValueError("G10_FAIL")

        if result.g11_canonical_mint is not True:
            raise ValueError("G11_FAIL")

        if result.g12_treasury_ata is not True:
            raise ValueError("G12_FAIL")

        if result.g13_amount_sufficient is not True:
            raise ValueError("G13_FAIL")

        if result.mint != "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v":
            raise ValueError("MINT_MISMATCH")

        if result.destination_ata != "2h94FV5fDAPLQiVk7iXX1uTCkyT54TkDe1J2NEji2uc2":
            raise ValueError("ATA_MISMATCH")

        if result.amount is None:
            raise ValueError("MISSING_AMOUNT")

        # CFEL seal occurs only after every authenticated gate.
        event = {
            "id": f"cfel_{int(time.time())}",
            "timestamp": datetime.utcnow().isoformat() + "Z",
            "type": "SETTLEMENT",
            "signature": result.signature,
            "slot": result.slot,
            "block_time": result.block_time,
            "status": result.status,
            "meta_err": result.meta_err,
            "finalized": result.finalized,
            "g10_usdc_transfer": result.g10_usdc_transfer,
            "g11_canonical_mint": result.g11_canonical_mint,
            "g12_treasury_ata": result.g12_treasury_ata,
            "g13_amount_sufficient": result.g13_amount_sufficient,
            "mint": result.mint,
            "destination_ata": result.destination_ata,
            "amount": str(result.amount),
            "verification_source": result.verification_source,
            "previous_hash": (
                self.events[-1]["hash"]
                if self.events else "GENESIS"
            ),
        }

        event["hash"] = self._hash(event)
        self.events.append(event)
        LEDGER_FILE.write_text(
            json.dumps(self.events, indent=2),
            encoding="utf-8",
        )

        print(f"Authenticated CFEL seal → {event['id']}")
        print(f"Hash: {event['hash'][:16]}...")
        return event

    def verify(self):
        previous = "GENESIS"

        for event in self.events:
            if event.get("previous_hash") != previous:
                return False

            expected = self._hash(
                {
                    k: v
                    for k, v in event.items()
                    if k != "hash"
                }
            )

            if event.get("hash") != expected:
                return False

            previous = event["hash"]

        return True
