import json
import urllib.request
import urllib.error

from pathlib import Path
import json

CONFIG_PATH = (
    Path(__file__).resolve().parents[1]
    / "config"
    / "mios.json"
)

with CONFIG_PATH.open(encoding="utf-8") as f:
    _CONFIG = json.load(f)

RPC_URL = _CONFIG["rpc"]


class RPCError(Exception):
    pass


def call(method, params):
    body = json.dumps({
        "jsonrpc": "2.0",
        "id": 1,
        "method": method,
        "params": params
    }).encode()

    req = urllib.request.Request(
        RPC_URL,
        data=body,
        headers={"Content-Type": "application/json"}
    )

    try:
        with urllib.request.urlopen(req, timeout=10) as response:
            result = json.load(response)
    except urllib.error.HTTPError as e:
        raise RPCError(f"HTTP_{e.code}")
    except Exception as e:
        raise RPCError(type(e).__name__)

    if "error" in result:
        raise RPCError(
            f"RPC_{result['error'].get('code')}: "
            f"{result['error'].get('message')}"
        )

    return result["result"]


def get_latest_blockhash():
    result = call(
        "getLatestBlockhash",
        [{"commitment": "confirmed"}]
    )

    value = result["value"]

    if not value.get("blockhash"):
        raise RPCError("missing_blockhash")

    if not value.get("lastValidBlockHeight"):
        raise RPCError("missing_last_valid_block_height")

    return {
        "slot": result["context"]["slot"],
        "blockhash": value["blockhash"],
        "lastValidBlockHeight": value["lastValidBlockHeight"]
    }


if __name__ == "__main__":
    try:
        data = get_latest_blockhash()

        print("SOLANA RPC: PASS")
        print("SLOT:", data["slot"])
        print("BLOCKHASH:", data["blockhash"])
        print("LAST_VALID_BLOCK_HEIGHT:",
              data["lastValidBlockHeight"])

    except RPCError as e:
        print("SOLANA RPC: FAIL")
        print("REASON:", e)
        raise SystemExit(1)
