#!/usr/bin/env python3
import json
import time
from pathlib import Path
from dataclasses import dataclass
from decimal import Decimal
from typing import Any, Dict, Optional

USDC_MINT = "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"
TREASURY_ATA = "2h94FV5fDAPLQiVk7iXX1uTCkyT54TkDe1J2NEji2uc2"
VERIFICATION_SOURCE = "RPC_VERIFIER"


# MIOS local RPC adapter binding.
# Loaded by file path to avoid collision with the installed
# site-packages ``solana.rpc`` package.
import importlib.util

_LOCAL_RPC_PATH = Path(__file__).resolve().parents[1] / "solana" / "rpc.py"
_LOCAL_RPC_SPEC = importlib.util.spec_from_file_location(
    "mios_local_rpc_adapter",
    _LOCAL_RPC_PATH,
)

if _LOCAL_RPC_SPEC is None or _LOCAL_RPC_SPEC.loader is None:
    raise ImportError("MIOS_RPC_ADAPTER_LOAD_FAILED")

_LOCAL_RPC_MODULE = importlib.util.module_from_spec(_LOCAL_RPC_SPEC)
_LOCAL_RPC_SPEC.loader.exec_module(_LOCAL_RPC_MODULE)

rpc = _LOCAL_RPC_MODULE.call


def wait_finalized(signature: str):
    for _ in range(20):
        tx = rpc("getTransaction", [
            signature,
            {
                "encoding": "json",
                "maxSupportedTransactionVersion": 0,
                "commitment": "finalized",
            },
        ])
        if tx is not None:
            return tx
        time.sleep(3)
    raise Exception("Finalized timeout")


@dataclass(frozen=True)
class AuthenticatedVerifierResult:
    signature: str
    slot: int
    block_time: Optional[int]
    status: str
    meta_err: Any
    finalized: bool
    g10_usdc_transfer: bool
    g11_canonical_mint: bool
    g12_treasury_ata: bool
    g13_amount_sufficient: bool
    mint: Optional[str]
    destination_ata: Optional[str]
    amount: Optional[Decimal]
    verification_source: str


def _extract_usdc_transfer(tx: Dict[str, Any]):
    """
    Extract only an actual SPL-token transfer to the canonical
    treasury ATA. Native SOL transfers are never accepted as USDC.
    """
    message = tx.get("transaction", {}).get("message", {})
    instructions = message.get("instructions", [])

    found = []

    for ix in instructions:
        program = ix.get("program")
        program_id = ix.get("programId")
        parsed = ix.get("parsed", {})

        if program not in ("spl-token", "spl-token-2022"):
            continue

        if program_id not in (
            "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA",
            "TokenzQdBNbLqP5VEhdkAS6EPFLC1PHnBqCXEpPxuEb",
        ):
            continue

        if parsed.get("type") not in ("transfer", "transferChecked"):
            continue

        info = parsed.get("info", {})
        mint = info.get("mint")
        destination = info.get("destination")
        token_amount = info.get("tokenAmount")

        if mint is None or destination is None or token_amount is None:
            continue

        try:
            amount = Decimal(str(token_amount.get("amount")))
        except Exception:
            continue

        found.append(
            {
                "mint": mint,
                "destination_ata": destination,
                "amount": amount,
            }
        )

    return found


def verify_transaction(signature: str, invoice: Dict[str, Any]):
    """
    RPC is the sole transaction-truth source.
    Invoice supplies the authoritative expected amount and destination.
    """
    tx = rpc("getTransaction", [
        signature,
        {
            "encoding": "json",
            "maxSupportedTransactionVersion": 0,
            "commitment": "finalized",
        },
    ])

    if not tx:
        raise Exception("Transaction not found")

    meta = tx.get("meta", {})
    meta_err = meta.get("err")

    if meta_err is not None:
        raise Exception(f"meta.err != null: {meta_err}")

    slot = tx.get("slot")
    block_time = tx.get("blockTime")

    expected_amount = invoice.get("expected_amount_usdc")
    destination_ata = invoice.get("destination_ata", TREASURY_ATA)

    if expected_amount is None:
        raise Exception("Invoice expected_amount_usdc is required")

    expected_amount = Decimal(str(expected_amount))

    # RPC getTransaction with finalized commitment is the
    # authoritative finalized read used by this verifier.
    finalized = True

    candidates = _extract_usdc_transfer(tx)

    g10 = len(candidates) > 0

    if not g10:
        raise Exception("G10_FAIL: no USDC SPL transfer")

    matching_mint = [
        c for c in candidates
        if c["mint"] == USDC_MINT
    ]

    g11 = len(matching_mint) > 0
    if not g11:
        raise Exception("G11_FAIL: canonical USDC mint absent")

    matching_ata = [
        c for c in matching_mint
        if c["destination_ata"] == destination_ata
    ]

    g12 = len(matching_ata) > 0
    if not g12:
        raise Exception("G12_FAIL: treasury ATA mismatch")

    # G12A-G12D: authoritative destination account-state gate.
    account_state = rpc("getAccountInfo", [
        destination_ata,
        {
            "encoding": "jsonParsed",
            "commitment": "finalized",
        },
    ])

    account_value = account_state.get("value")

    # G12A — destination account must exist.
    if account_value is None:
        raise Exception("G12A_FAIL: destination account absent")

    # G12B — destination must be owned by the canonical SPL Token Program.
    if account_value.get("owner") != (
        "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"
    ):
        raise Exception("G12B_FAIL: destination not owned by Token Program")

    parsed = (
        account_value.get("data", {})
        .get("parsed", {})
    )

    account_info = parsed.get("info", {})

    # G12C — destination token account must contain canonical USDC mint.
    if account_info.get("mint") != USDC_MINT:
        raise Exception("G12C_FAIL: destination mint mismatch")

    # G12D — token-account authority must equal treasury owner.
    if account_info.get("owner") != (
        "GPFL3KoAZkiArX6e3hogpQQWKFVnQg24tCPvzaD5tukq"
    ):
        raise Exception("G12D_FAIL: token-account owner mismatch")

    # Use the matching canonical transfer only.
    transfer = matching_ata[0]
    amount = transfer["amount"]

    g13 = amount >= expected_amount
    if not g13:
        raise Exception(
            f"G13_INSUFFICIENT: {amount} < {expected_amount}"
        )

    return AuthenticatedVerifierResult(
        signature=signature,
        slot=slot,
        block_time=block_time,
        status="VERIFIED",
        meta_err=None,
        finalized=finalized,
        g10_usdc_transfer=True,
        g11_canonical_mint=True,
        g12_treasury_ata=True,
        g13_amount_sufficient=True,
        mint=transfer["mint"],
        destination_ata=transfer["destination_ata"],
        amount=amount,
        verification_source=VERIFICATION_SOURCE,
    )


def full_verify_and_lock(signature: str, invoice: Dict[str, Any]):
    result = verify_transaction(signature, invoice)

    from cfel.ledger import CFELLedger

    ledger = CFELLedger()
    event = ledger.add_authenticated_settlement(result)

    print("Finalized + Authenticated + G10-G13 + CFEL Locked")
    return event


if __name__ == "__main__":
    import sys

    print(
        "Usage: verify_and_lock.py <signature> <invoice_json>"
    )
