import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]

CONFIG = ROOT / "src/config/mios.json"
STATUS = ROOT / "src/runtime/status.json"
PIPELINE = ROOT / "src/transaction/pipeline.json"


def load(path):
    with path.open() as f:
        return json.load(f)


def boot():
    config = load(CONFIG)
    pipeline = load(PIPELINE)

    state = {
        "state": "READY",
        "build": "BOOTSTRAP",
        "blockchain": "NOT_CONNECTED",
        "settlement": "NOT_STARTED",
        "verification": "NOT_STARTED",
        "pipeline_steps": len(pipeline["pipeline"]),
        "hard_fail_gates": len(pipeline["hard_fail"])
    }

    STATUS.write_text(json.dumps(state, indent=2))

    print("MIOS")
    print("Mucize Integration Operating System")
    print("VERSION:", config["version"])
    print("NETWORK:", config["network"])
    print("STATE:", state["state"])
    print("PIPELINE STEPS:", state["pipeline_steps"])
    print("HARD-FAIL GATES:", state["hard_fail_gates"])


if __name__ == "__main__":
    boot()
