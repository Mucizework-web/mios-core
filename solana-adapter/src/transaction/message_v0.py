import json
import hashlib
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


class MessageV0Error(Exception):
    pass


def compile_message(tx):
    required = [
        "destination",
        "fee_payer",
        "signer",
        "program_id",
        "instructions",
        "recent_blockhash",
    ]

    missing = [x for x in required if not tx.get(x)]
    if missing:
        raise MessageV0Error(
            "MESSAGE_V0_REJECTED: " + ",".join(missing)
        )

    if not isinstance(tx["instructions"], list):
        raise MessageV0Error("MESSAGE_V0_REJECTED: invalid_instructions")

    if not tx["instructions"]:
        raise MessageV0Error("MESSAGE_V0_REJECTED: empty_instruction")

    message = {
        "version": 0,
        "header": {
            "fee_payer": tx["fee_payer"],
            "signer": tx["signer"]
        },
        "recent_blockhash": tx["recent_blockhash"],
        "instructions": tx["instructions"]
    }

    canonical = json.dumps(
        message,
        sort_keys=True,
        separators=(",", ":")
    ).encode()

    message["canonical_hash"] = hashlib.sha256(canonical).hexdigest()

    return message


if __name__ == "__main__":
    tx = {
        "destination": "DESTINATION",
        "fee_payer": "FEE_PAYER",
        "signer": "SIGNER",
        "program_id": "PROGRAM_ID",
        "recent_blockhash": "BLOCKHASH",
        "instructions": [
            {
                "program_id": "PROGRAM_ID",
                "accounts": [],
                "data": ""
            }
        ]
    }

    result = compile_message(tx)

    print("MESSAGE_V0: PASS")
    print("VERSION:", result["version"])
    print("FEE_PAYER:", result["header"]["fee_payer"])
    print("BLOCKHASH:", result["recent_blockhash"])
    print("CANONICAL_HASH:", result["canonical_hash"])
