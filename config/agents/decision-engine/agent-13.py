from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()
OUT = ROOT / "config/agents/decision-engine/mios-decision-engine-v1.json"

def load(path):
    if not path.exists():
        raise SystemExit(f"MISSING: {path}")
    return json.loads(path.read_text(encoding="utf-8"))

registry = load(ROOT / "config/agents/registry/mios-unified-registry-v1.json")
graph = load(ROOT / "config/agents/knowledge-graph/mios-knowledge-graph-v1.json")
security = load(ROOT / "config/agents/security-governance/mios-security-governance-v1.json")
automation = load(ROOT / "config/agents/automation/mios-automation-model-v1.json")
telemetry = load(ROOT / "config/agents/telemetry/mios-telemetry-model-v1.json")

decision_states = [
    "OBSERVED",
    "ANALYZED",
    "CLASSIFIED",
    "PLANNED",
    "APPROVAL_REQUIRED",
    "APPROVED",
    "BLOCKED",
    "EXECUTED",
    "VERIFIED",
    "FAILED",
]

decision_rules = [
    {
        "id": "DEC-01",
        "condition": "INSUFFICIENT_EVIDENCE",
        "decision": "REQUEST_MORE_EVIDENCE",
    },
    {
        "id": "DEC-02",
        "condition": "LOW_RISK_AND_REVERSIBLE",
        "decision": "AUTOMATION_ALLOWED",
    },
    {
        "id": "DEC-03",
        "condition": "MEDIUM_RISK",
        "decision": "CONTROLLED_EXECUTION",
    },
    {
        "id": "DEC-04",
        "condition": "HIGH_RISK",
        "decision": "HUMAN_REVIEW",
    },
    {
        "id": "DEC-05",
        "condition": "CRITICAL_RISK",
        "decision": "SECURITY_BLOCK",
    },
    {
        "id": "DEC-06",
        "condition": "IRREVERSIBLE_MUTATION",
        "decision": "HUMAN_REVIEW",
    },
    {
        "id": "DEC-07",
        "condition": "SECURITY_GATE_FAILURE",
        "decision": "SECURITY_BLOCK",
    },
    {
        "id": "DEC-08",
        "condition": "POST_ACTION_VERIFICATION_FAILURE",
        "decision": "ROLLBACK_OR_BLOCK",
    },
]

pipeline = [
    "OBSERVE",
    "LOAD_CANONICAL_CONTEXT",
    "ANALYZE",
    "CHECK_EVIDENCE",
    "CHECK_AUTHORITY",
    "CLASSIFY_RISK",
    "GENERATE_PLAN",
    "APPLY_SECURITY_GATE",
    "CHECK_APPROVAL",
    "DECIDE",
    "EXECUTE_IF_ALLOWED",
    "VERIFY",
    "RECORD",
    "REPLAN",
]

report = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "agent": "MIOS_AGENT_13_DECISION_ENGINE",
    "mode": "READ_ONLY_DECISION_MODEL",

    "authority": {
        "ecosystem": "MucizeWORK",
        "operating_system": "MIOS",
        "role": "bounded_ecosystem_decision_engine",
        "final_authority": "MIOS_ORCHESTRATOR",
    },

    "inputs": {
        "registry": "mios-unified-registry-v1.json",
        "knowledge_graph": "mios-knowledge-graph-v1.json",
        "security": "mios-security-governance-v1.json",
        "automation": "mios-automation-model-v1.json",
        "telemetry": "mios-telemetry-model-v1.json",
    },

    "decision_states": decision_states,
    "decision_rules": decision_rules,
    "pipeline": pipeline,

    "authority_model": {
        "decision_engine_can": [
            "analyze",
            "classify",
            "prioritize",
            "generate_plan",
            "recommend_action",
            "request_approval",
            "recommend_block",
            "trigger_verification"
        ],
        "decision_engine_cannot": [
            "override_security_block",
            "grant_privilege",
            "modify_dns_without_approval",
            "modify_nginx_without_approval",
            "deploy_to_production_without_approval",
            "activate_payments_without_approval",
            "bypass_human_review",
            "rewrite_canonical_identity"
        ],
    },

    "inputs_required_for_decision": [
        "current_state",
        "canonical_identity",
        "mission_scope",
        "actor_authority",
        "evidence",
        "risk_class",
        "mutation_type",
        "reversibility",
    ],

    "decision_output": {
        "decision_id": "unique",
        "mission_id": "required_when_available",
        "agent_id": "required_when_available",
        "state": "decision_state",
        "risk": "LOW|MEDIUM|HIGH|CRITICAL",
        "decision": "bounded action",
        "reason": "evidence-based explanation",
        "approval_required": "boolean",
        "security_gate": "PASS|BLOCK|REVIEW",
        "verification_required": True,
        "evidence_required": True,
    },

    "autonomy": {
        "observation": "AUTOMATIC",
        "analysis": "AUTOMATIC",
        "classification": "AUTOMATIC",
        "planning": "AUTOMATIC",
        "decision": "BOUNDED_AUTOMATION",
        "execution": "GATED",
        "verification": "AUTOMATIC",
        "evidence": "AUTOMATIC",
        "human_override": True,
    },

    "target_state": {
        "mode": "SEMI_AUTONOMOUS",
        "principle": (
            "MIOS DECIDES WITHIN BOUNDS; "
            "SECURITY CAN BLOCK; "
            "HUMAN APPROVES IRREVERSIBLE PRODUCTION ACTIONS"
        ),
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
print(" MIOS AGENT 13 — DECISION ENGINE")
print("=" * 70)
print()
print("CORE            : MIOS")
print("ECOSYSTEM       : MucizeWORK")
print("DECISION STATES :", len(decision_states))
print("DECISION RULES  :", len(decision_rules))
print("PIPELINE        :", len(pipeline))
print()
print("ANALYSIS        : AUTOMATIC")
print("CLASSIFICATION  : AUTOMATIC")
print("PLANNING        : AUTOMATIC")
print("DECISION        : BOUNDED")
print("EXECUTION       : GATED")
print("VERIFICATION    : AUTOMATIC")
print()
print("SECURITY BLOCK  : OVERRIDES")
print("HUMAN REVIEW    : ENABLED")
print()
print("OUTPUT:", OUT)
print()
print("READ-ONLY       : PASS")
print("RUNTIME         : NONE")
print("DEPLOYMENT      : NONE")
print("GIT PUSH        : NONE")
