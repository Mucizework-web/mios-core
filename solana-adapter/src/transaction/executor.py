import json
import time
import base64
import httpx
from pathlib import Path
from solders.keypair import Keypair
from solders.pubkey import Pubkey
from solders.system_program import transfer, TransferParams
from solders.transaction import Transaction
from solders.message import Message
from solders.hash import Hash

ROOT = Path(__file__).resolve().parents[2]
CONFIG = ROOT / "src/config/mios.json"
STATUS = ROOT / "src/runtime/status.json"
EVIDENCE_DIR = ROOT / "src/evidence"

def load_config():
    with CONFIG.open() as f:
        return json.load(f)

def update_status(updates: dict):
    state = {}
    if STATUS.exists():
        state = json.loads(STATUS.read_text())
    state.update(updates)
    STATUS.write_text(json.dumps(state, indent=2))

def rpc_call(rpc_url: str, method: str, params):
    payload = {
        "jsonrpc": "2.0",
        "id": 1,
        "method": method,
        "params": params
    }
    with httpx.Client(timeout=30) as client:
        r = client.post(rpc_url, json=payload)
        r.raise_for_status()
        data = r.json()
        if "error" in data:
            raise Exception(data["error"])
        return data["result"]

def execute_settlement(private_key_base58: str, destination: str, amount_sol: float):
    config = load_config()
    rpc_url = config.get("rpc", "https://api.mainnet-beta.solana.com")

    update_status({
        "blockchain": "CONNECTING",
        "settlement": "IN_PROGRESS",
        "verification": "PENDING"
    })

    try:
        kp = Keypair.from_base58_string(private_key_base58)
        to_pubkey = Pubkey.from_string(destination)
        lamports = int(amount_sol * 1_000_000_000)

        print(f"[MIOS] From : {kp.pubkey()}")
        print(f"[MIOS] To   : {destination}")
        print(f"[MIOS] Amt  : {amount_sol} SOL ({lamports} lamports)")

        # Latest blockhash
        bh = rpc_call(rpc_url, "getLatestBlockhash", [{"commitment": "finalized"}])
        recent_blockhash = Hash.from_string(bh["value"]["blockhash"])

        # Transfer ix
        ix = transfer(TransferParams(
            from_pubkey=kp.pubkey(),
            to_pubkey=to_pubkey,
            lamports=lamports
        ))

        msg = Message.new_with_blockhash([ix], kp.pubkey(), recent_blockhash)
        tx = Transaction.new_unsigned(msg)
        tx.sign([kp], recent_blockhash)

        # Serialize to base64
        raw_tx = base64.b64encode(bytes(tx)).decode("utf-8")
        print("[MIOS] Sending transaction...")
        sig_str = rpc_call(rpc_url, "sendTransaction", [
            raw_tx,
            {"encoding": "base64", "skipPreflight": False, "preflightCommitment": "confirmed"}
        ])
        print(f"[MIOS] Signature: {sig_str}")

        # Confirm
        print("[MIOS] Waiting for confirmation...")
        final_status = "UNKNOWN"
        for i in range(40):
            time.sleep(1.5)
            statuses = rpc_call(rpc_url, "getSignatureStatuses", [[sig_str]])
            if statuses["value"] and statuses["value"][0]:
                st = statuses["value"][0]
                if st.get("err"):
                    raise Exception(f"On-chain error: {st['err']}")
                conf = st.get("confirmationStatus")
                if conf in ["confirmed", "finalized"]:
                    final_status = conf.capitalize()
                    break
            print(f"  ... waiting ({i+1}/40)")
        else:
            raise Exception("confirmation_timeout")

        slot = rpc_call(rpc_url, "getSlot", [{"commitment": "finalized"}])

        # Evidence
        EVIDENCE_DIR.mkdir(parents=True, exist_ok=True)
        record = {
            "program_id": "11111111111111111111111111111111",
            "instruction": "transfer",
            "signature": sig_str,
            "slot": slot,
            "block_time": int(time.time()),
            "status": final_status,
            "finalized": final_status == "Finalized",
            "verified": True,
            "from": str(kp.pubkey()),
            "to": destination,
            "amount_sol": amount_sol,
            "lamports": lamports
        }
        evidence_path = EVIDENCE_DIR / f"settlement_{sig_str[:16]}.json"
        evidence_path.write_text(json.dumps(record, indent=2))

        update_status({
            "blockchain": "CONNECTED",
            "settlement": "COMPLETED",
            "verification": "VERIFIED",
            "last_signature": sig_str,
            "last_evidence": str(evidence_path)
        })

        print("=" * 50)
        print("[MIOS] SUCCESS")
        print(f"[MIOS] Signature : {sig_str}")
        print(f"[MIOS] Status    : {final_status}")
        print(f"[MIOS] Slot      : {slot}")
        print(f"[MIOS] Evidence  : {evidence_path}")
        print("=" * 50)
        return sig_str

    except Exception as e:
        update_status({
            "settlement": "FAILED",
            "verification": "FAILED",
            "error": str(e)
        })
        print(f"[MIOS] FAILED: {e}")
        raise

if __name__ == "__main__":
    print("MIOS Settlement Executor ready (base64)")
