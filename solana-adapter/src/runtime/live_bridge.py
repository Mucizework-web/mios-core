import os
import json
import subprocess
from pathlib import Path

BASE = Path("/home/yunuskalkan/01_MIOS_CORE/MIOS_ROOT/solana-adapter")
EXECUTOR = BASE / "src/transaction/run_settlement.py"
STATUS_FILE = BASE / "src/runtime/status.json"

def load_status():
    if STATUS_FILE.exists():
        return json.loads(STATUS_FILE.read_text())
    return {}

def trigger_settlement(destination: str, amount: float = 0.001):
    private_key = os.environ.get("MIOS_PRIVATE_KEY")
    if not private_key:
        print("❌ MIOS_PRIVATE_KEY environment variable bulunamadı")
        return False

    print(f"🚀 Settlement tetiklendi → {destination} | {amount} SOL")

    try:
        result = subprocess.run(
            [
                "python",
                str(EXECUTOR),
                private_key,
                destination,
                str(amount)
            ],
            cwd=BASE,
            env={**os.environ, "PYTHONPATH": "src"},
            capture_output=True,
            text=True,
            timeout=90
        )

        print(result.stdout)
        if result.returncode == 0:
            print("✅ Settlement BAŞARILI")
            return True
        else:
            print("❌ Settlement BAŞARISIZ")
            print(result.stderr)
            return False
    except Exception as e:
        print(f"❌ Hata: {e}")
        return False

if __name__ == "__main__":
    print("MIOS Live Bridge v2 aktif")
    print("Settlement sistemi bağlı.")
    status = load_status()
    print("Mevcut status:", json.dumps(status, indent=2))
