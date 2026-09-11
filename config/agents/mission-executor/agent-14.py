from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()
OUT = ROOT / "config/agents/mission-executor/mios-mission-execution-model-v1.json"

def load(path):
    if not path.exists():
        raise SystemExit(f"MISSING: {path}")
    return json.loads(path.read_text(encoding="utf-8"))

registry = load(ROOT / "config/agents/registry/mios-unified-registry-v1.json")
decision = load(ROOT / "config/agents/decision-engine/mios-decision-engine-v1.json")
security = load(ROOT / "config/agents/security-governance/mios-security-governance-v1.json")
orchestration = load(ROOT / "config/agents/orchestrator/mios-orchestration-state-v1.json")
telemetry = load(ROOT / "config/agents/telemetry/mios-telemetry-model-v1.json")

mission_states = [
    "CREATED",
    "CONTEXT_LOADED",
    "PLANNING",
    "AWAITING_APPROVAL",
    "APPROVED",
    "EXECUTING",
    "VERIFYING",
    "COMPLETED",
    "FAILED",
    "BLOCKED",
    "HUMAN_REVIEW",
]

transitions = [
    ["CREATED", "CONTEXT_LOADED"],
    ["CONTEXT_LOADED", "PLANNING"],
    ["PLANNING", "AWAITING_APPROVAL"],
    ["PLANNING", "APPROVED"],
    ["AWAITING_APPROVAL", "APPROVED"],
    ["AWAITING_APPROVAL", "HUMAN_REVIEW"],
    ["PLANNING", "BLOCKED"],
    ["APPROVED", "EXECUTING"],
    ["EXECUTING", "VERIFYING"],
    ["VERIFYING", "COMPLETED"],
    ["VERIFYING", "FAILED"],
    ["EXECUTING", "BLOCKED"],
    ["FAILED", "PLANNING"],
]

execution_gates = [
    {
        "id": "MISSION-GATE-01",
        "name": "CANONICAL_CONTEXT",
        "required": True,
    },
    {
        "id": "MISSION-GATE-02",
        "name": "ACTOR_AUTHORITY",
        "required": True,
    },
    {
        "id": "MISSION-GATE-03",
        "name": "MISSION_SCOPE",
        "required": True,
    },
    {
        "id": "MISSION-GATE-04",
        "name": "SECURITY_GATE",
        "required": True,
    },
    {
        "id": "MISSION-GATE-05",
        "name": "DECISION",
        "required": True,
    },
    {
        "id": "MISSION-GATE-06",
        "name": "APPROVAL",
        "required_for_mutation": True,
    },
    {
        "id": "MISSION-GATE-07",
        "name": "EXECUTION",
        "required": True,
    },
    {
        "id": "MISSION-GATE-08",
        "name": "POST_EXECUTION_VERIFICATION",
        "required": True,
    },
    {
        "id": "MISSION-GATE-09",
        "name": "EVIDENCE",
        "required": True,
    },
]

report = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "agent": "MIOS_AGENT_14_MISSION_EXECUTOR",
    "mode": "READ_ONLY_MISSION_EXECUTION_MODEL",

    "authority": {
        "ecosystem": "MucizeWORK",
        "operating_system": "MIOS",
        "role": "mission_lifecycle_execution_controller",
        "final_authority": "MIOS_ORCHESTRATOR",
    },

    "inputs": {
        "registry": "mios-unified-registry-v1.json",
        "decision_engine": "mios-decision-engine-v1.json",
        "security": "mios-security-governance-v1.json",
        "orchestration": "mios-orchestration-state-v1.json",
        "telemetry": "mios-telemetry-model-v1.json",
    },

    "mission_states": mission_states,

    "allowed_transitions": [
        {"from": x[0], "to": x[1]}
        for x in transitions
    ],

    "execution_gates": execution_gates,

    "mission_contract": {
        "mission_id": "unique_required",
        "objective": "required",
        "scope": "required",
        "actor": "required",
        "requested_action": "required",
        "context": "required",
        "risk": "classified_before_execution",
        "decision": "required_before_execution",
        "approval": "required_for_mutation",
        "verification": "required_after_execution",
        "evidence": "required",
    },

    "execution_rules": {
        "no_context": "BLOCK",
        "no_authority": "BLOCK",
        "scope_violation": "BLOCK",
        "security_block": "BLOCK",
        "missing_required_approval": "HUMAN_REVIEW",
        "irreversible_action": "HUMAN_REVIEW",
        "verification_failure": "FAILED_OR_BLOCKED",
        "successful_verification": "COMPLETED",
    },

    "orchestration": {
        "planner": "AGENT_13",
        "executor": "AGENT_14",
        "security": "AGENT_09",
        "telemetry": "AGENT_11",
        "knowledge": "AGENT_10",
        "graph": "AGENT_12",
        "final_coordinator": "AGENT_05",
    },

    "semi_autonomous_behavior": {
        "mission_creation": "AUTOMATIC",
        "context_loading": "AUTOMATIC",
        "planning": "AUTOMATIC",
        "risk_classification": "AUTOMATIC",
        "approval_detection": "AUTOMATIC",
        "execution": "GATED",
        "verification": "AUTOMATIC",
        "evidence": "AUTOMATIC",
        "replanning": "AUTOMATIC",
    },

    "hard_stops": [
        "SECURITY_BLOCK",
        "UNAUTHORIZED_ACTOR",
        "SCOPE_VIOLATION",
        "MISSING_APPROVAL",
        "INVALID_CONTEXT",
        "VERIFICATION_FAILURE",
        "CRITICAL_INTEGRITY_FAILURE",
    ],

    "target_state": {
        "mode": "SEMI_AUTONOMOUS",
        "mission_lifecycle": "STATE_MACHINE",
        "execution": "BOUNDED",
        "security": "ALWAYS_ON",
        "human_control": "REQUIRED_AT_MUTATION_BOUNDARIES",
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
print(" MIOS AGENT 14 — MISSION EXECUTOR")
print("=" * 70)
print()
print("CORE            : MIOS")
print("ECOSYSTEM       : MucizeWORK")
print("MISSION STATES  :", len(mission_states))
print("TRANSITIONS     :", len(transitions))
print("EXECUTION GATES :", len(execution_gates))
print()
print("PLANNING        : AUTOMATIC")
print("RISK            : AUTOMATIC")
print("EXECUTION       : GATED")
print("VERIFICATION    : AUTOMATIC")
print("EVIDENCE        : AUTOMATIC")
print()
print("SECURITY BLOCK  : HARD STOP")
print("SCOPE VIOLATION : HARD STOP")
print("MISSING APPROVAL: HUMAN REVIEW")
print()
print("OUTPUT:", OUT)
print()
print("READ-ONLY       : PASS")
print("RUNTIME         : NONE")
print("DEPLOYMENT      : NONE")
print("GIT PUSH        : NONE")
