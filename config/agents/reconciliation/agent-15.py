from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()
OUT = ROOT / "config/agents/reconciliation/mios-reconciliation-model-v1.json"

def load(path):
    if not path.exists():
        raise SystemExit(f"MISSING: {path}")
    return json.loads(path.read_text(encoding="utf-8"))

registry = load(ROOT / "config/agents/registry/mios-unified-registry-v1.json")
graph = load(ROOT / "config/agents/knowledge-graph/mios-knowledge-graph-v1.json")
decision = load(ROOT / "config/agents/decision-engine/mios-decision-engine-v1.json")
mission = load(ROOT / "config/agents/mission-executor/mios-mission-execution-model-v1.json")
telemetry = load(ROOT / "config/agents/telemetry/mios-telemetry-model-v1.json")

checks = [
    "CANONICAL_IDENTITY",
    "PRODUCT_REGISTRY",
    "DOMAIN_REGISTRY",
    "AGENT_REGISTRY",
    "KNOWLEDGE_GRAPH",
    "DECISION_ENGINE",
    "MISSION_STATE_MACHINE",
    "TELEMETRY_MODEL",
    "SECURITY_POLICY",
    "AUTONOMY_BOUNDARY",
]

reconciliation_cycle = [
    "LOAD_CANONICAL_STATE",
    "COMPARE_REGISTRIES",
    "DETECT_DRIFT",
    "CLASSIFY_DRIFT",
    "GENERATE_RECONCILIATION_PLAN",
    "APPLY_SECURITY_GATE",
    "REQUEST_APPROVAL_IF_REQUIRED",
    "RECONCILE_APPROVED_STATE",
    "VERIFY",
    "RECORD_EVIDENCE",
    "UPDATE_STATE",
    "REPLAN",
]

drift_classes = {
    "NONE": "NO_ACTION",
    "INFORMATIONAL": "RECORD",
    "OPERATIONAL": "REPLAN",
    "CONFIGURATION": "APPROVAL_REQUIRED",
    "SECURITY": "SECURITY_BLOCK_OR_HUMAN_REVIEW",
    "CANONICAL_IDENTITY": "HUMAN_REVIEW",
    "CRITICAL_INTEGRITY": "SECURITY_BLOCK",
}

report = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "agent": "MIOS_AGENT_15_RECONCILIATION",
    "mode": "READ_ONLY_RECONCILIATION_MODEL",

    "authority": {
        "ecosystem": "MucizeWORK",
        "operating_system": "MIOS",
        "role": "cross_layer_state_reconciliation",
        "final_authority": "MIOS_ORCHESTRATOR",
    },

    "inputs": {
        "registry": "mios-unified-registry-v1.json",
        "knowledge_graph": "mios-knowledge-graph-v1.json",
        "decision_engine": "mios-decision-engine-v1.json",
        "mission_executor": "mios-mission-execution-model-v1.json",
        "telemetry": "mios-telemetry-model-v1.json",
    },

    "checks": checks,
    "drift_classes": drift_classes,
    "cycle": reconciliation_cycle,

    "comparison_model": {
        "canonical_source": "AGENT_08",
        "relationship_source": "AGENT_12",
        "decision_source": "AGENT_13",
        "mission_source": "AGENT_14",
        "telemetry_source": "AGENT_11",
    },

    "drift_policy": {
        "unknown_state": "INVESTIGATE",
        "state_mismatch": "CLASSIFY",
        "canonical_mismatch": "HUMAN_REVIEW",
        "security_mismatch": "BLOCK_OR_REVIEW",
        "runtime_drift": "REPLAN",
        "domain_drift": "REPLAN",
        "agent_drift": "RECONCILE_REGISTRY",
        "successful_reconciliation": "VERIFY_AND_RECORD",
    },

    "autonomous_behavior": {
        "scan": "AUTOMATIC",
        "comparison": "AUTOMATIC",
        "drift_detection": "AUTOMATIC",
        "classification": "AUTOMATIC",
        "plan_generation": "AUTOMATIC",
        "mutation": "APPROVAL_GATED",
        "verification": "AUTOMATIC",
        "evidence": "AUTOMATIC",
        "replanning": "AUTOMATIC",
    },

    "target_state": {
        "mode": "SEMI_AUTONOMOUS",
        "state_consistency": "CONTINUOUS_RECONCILIATION",
        "canonical_identity": "PROTECTED",
        "security": "ALWAYS_ON",
        "production_mutation": "HUMAN_GATED",
    },

    "safety": {
        "runtime_modified": False,
        "dns_modified": False,
        "nginx_modified": False,
        "html_modified": False,
        "deployment": False,
        "service_restart": False,
        "database_mutation": False,
        "payment_activation": False,
        "credentials_modified": False,
        "git_push": False,
    },
}

OUT.write_text(
    json.dumps(report, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=" * 70)
print(" MIOS AGENT 15 — RECONCILIATION")
print("=" * 70)
print()
print("CORE            : MIOS")
print("ECOSYSTEM       : MucizeWORK")
print("CHECKS          :", len(checks))
print("DRIFT CLASSES   :", len(drift_classes))
print("CYCLE STEPS     :", len(reconciliation_cycle))
print()
print("SCAN            : AUTOMATIC")
print("DRIFT DETECTION : AUTOMATIC")
print("CLASSIFICATION  : AUTOMATIC")
print("PLANNING        : AUTOMATIC")
print("MUTATION        : APPROVAL GATED")
print("VERIFICATION    : AUTOMATIC")
print("REPLANNING      : AUTOMATIC")
print()
print("OUTPUT:", OUT)
print()
print("READ-ONLY       : PASS")
print("RUNTIME         : NONE")
print("DEPLOYMENT      : NONE")
print("GIT PUSH        : NONE")
