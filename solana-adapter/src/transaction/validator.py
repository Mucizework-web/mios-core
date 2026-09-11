import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
PIPELINE = ROOT / "src/transaction/pipeline.json"


class ValidationError(Exception):
    pass


def load_pipeline():
    with PIPELINE.open() as f:
        return json.load(f)


def validate(tx):
    pipeline = load_pipeline()
    failures = []

    if not tx.get("destination"):
        failures.append("missing_destination")

    if not tx.get("fee_payer"):
        failures.append("missing_fee_payer")

    if not tx.get("signer"):
        failures.append("missing_signer")

    if not tx.get("program_id"):
        failures.append("invalid_program_id")

    if not tx.get("instructions"):
        failures.append("empty_instruction")

    hard_fail = set(pipeline["hard_fail"])
    blocked = [x for x in failures if x in hard_fail]

    if blocked:
        raise ValidationError(
            "TRANSACTION_REJECTED: " + ",".join(blocked)
        )

    return {
        "valid": True,
        "destination": tx["destination"],
        "fee_payer": tx["fee_payer"],
        "signer": tx["signer"],
        "program_id": tx["program_id"],
        "instruction_count": len(tx["instructions"])
    }


if __name__ == "__main__":
    invalid_tx = {}

    try:
        validate(invalid_tx)
        print("ERROR: invalid transaction was accepted")
        raise SystemExit(1)
    except ValidationError as e:
        print(e)
        print("VALIDATOR: PASS")
