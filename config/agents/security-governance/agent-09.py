from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()
OUT = ROOT / "config/agents/security-governance/mios-security-governance-v1.json"

def load(path):
    if not path.exists():
        raise SystemExit(f"MISSING: {path}")
    return json.loads(path.read_text(encoding="utf-8"))

registry = load(
    ROOT / "config/agents/registry/mios-unified-registry-v1.json"
)
orchestration = load(
    ROOT / "config/agents/orchestrator/mios-orchestration-state-v1.json"
)
automation = load(
    ROOT / "config/agents/automation/mios-automation-model-v1.json"
)

risk_levels = {
    "LOW": 0,
    "MEDIUM": 1,
    "HIGH": 2,
    "CRITICAL": 3,
}

controls = [
    {
        "id": "SEC-01",
        "name": "IDENTITY_AND_AUTHORIZATION",
        "default": "ENFORCE",
        "action": "VERIFY_ACTOR_SCOPE",
    },
    {
        "id": "SEC-02",
        "name": "DATA_MINIMIZATION",
        "default": "ENFORCE",
        "action": "LIMIT_SENSITIVE_DATA",
    },
    {
        "id": "SEC-03",
        "name": "AGENT_BOUNDARY",
        "default": "ENFORCE",
        "action": "DENY_PRIVILEGE_ESCALATION",
    },
    {
        "id": "SEC-04",
        "name": "MUTATION_GATE",
        "default": "ENFORCE",
        "action": "REQUIRE_APPROVAL",
    },
    {
        "id": "SEC-05",
        "name": "PRODUCTION_GATE",
        "default": "ENFORCE",
        "action": "REQUIRE_HUMAN_APPROVAL",
    },
    {
        "id": "SEC-06",
        "name": "EVIDENCE",
        "default": "ENFORCE",
        "action": "APPEND_AUDIT_RECORD",
    },
    {
        "id": "SEC-07",
        "name": "VERIFICATION",
        "default": "ENFORCE",
        "action": "VERIFY_POST_ACTION_STATE",
    },
]

risk_policy = {
    "LOW": {
        "execution": "AUTOMATION_ALLOWED",
        "approval": False,
    },
    "MEDIUM": {
        "execution": "CONTROLLED",
        "approval": False,
    },
    "HIGH": {
        "execution": "HUMAN_REVIEW",
        "approval": True,
    },
    "CRITICAL": {
        "execution": "SECURITY_BLOCK",
        "approval": True,
    },
}

mutation_policy = {
    "dns": "APPROVAL_REQUIRED",
    "html": "APPROVAL_REQUIRED",
    "nginx": "APPROVAL_REQUIRED",
    "deployment": "APPROVAL_REQUIRED",
    "service_restart": "APPROVAL_REQUIRED",
    "database": "APPROVAL_REQUIRED",
    "payments": "APPROVAL_REQUIRED",
    "customer_data": "APPROVAL_REQUIRED",
    "credentials": "APPROVAL_REQUIRED",
    "irreversible_action": "HUMAN_REVIEW",
}

pipeline = [
    "DETECT",
    "ANALYZE",
    "CLASSIFY",
    "CONTAIN",
    "APPROVE_OR_BLOCK",
    "EXECUTE",
    "VERIFY",
    "EVIDENCE",
    "CLOSE",
]

report = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "agent": "MIOS_AGENT_09_SECURITY_GOVERNANCE",
    "mode": "READ_ONLY_SECURITY_MODEL",

    "authority": {
        "ecosystem": "MucizeWORK",
        "operating_system": "MIOS",
        "role": "security_and_governance_control_layer",
    },

    "inputs": {
        "registry": "mios-unified-registry-v1.json",
        "orchestration": "mios-orchestration-state-v1.json",
        "automation": "mios-automation-model-v1.json",
    },

    "risk_levels": risk_levels,
    "risk_policy": risk_policy,
    "controls": controls,
    "mutation_policy": mutation_policy,
    "security_pipeline": pipeline,

    "agent_governance": {
        "scope_required": True,
        "mission_scope_required": True,
        "sensitive_data_minimization": True,
        "privilege_escalation_denied": True,
        "cross_agent_authority_denied": True,
        "security_block_overrides_execution": True,
        "evidence_required": True,
        "post_action_verification_required": True,
    },

    "critical_triggers": [
        "unauthorized_access",
        "privilege_escalation",
        "credential_exposure",
        "unexpected_production_mutation",
        "irreversible_security_change",
        "large_scale_sensitive_data_access",
        "payment_or_billing_anomaly",
        "integrity_verification_failure",
    ],

    "responses": {
        "HIGH": [
            "STOP_AUTOMATION",
            "HUMAN_REVIEW",
            "ESCALATE_ORCHESTRATOR",
            "CREATE_EVIDENCE",
        ],
        "CRITICAL": [
            "SECURITY_BLOCK",
            "CONTAIN",
            "BLOCK_MISSION",
            "ESCALATE_ORCHESTRATOR",
            "CREATE_IMMUTABLE_EVIDENCE",
        ],
    },

    "target_state": {
        "security": "ALWAYS_ON",
        "default": "DENY_FOR_UNAPPROVED_MUTATION",
        "automation": "BOUNDED",
        "human_control": "REQUIRED_AT_CRITICAL_BOUNDARIES",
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
    encoding="utf-8",
)

print("=" * 70)
print(" MIOS AGENT 09 — SECURITY & GOVERNANCE")
print("=" * 70)
print()
print("ECOSYSTEM       : MucizeWORK")
print("CORE            : MIOS")
print("CONTROLS        :", len(controls))
print("RISK LEVELS     :", len(risk_levels))
print("PIPELINE STEPS  :", len(pipeline))
print()
print("LOW      : AUTOMATION ALLOWED")
print("MEDIUM   : CONTROLLED")
print("HIGH     : HUMAN REVIEW")
print("CRITICAL : SECURITY BLOCK")
print()
print("DNS / HTML / NGINX / DEPLOYMENT : APPROVAL REQUIRED")
print("PAYMENTS / DATABASE / CREDENTIALS: APPROVAL REQUIRED")
print()
print("OUTPUT:", OUT)
print()
print("RUNTIME MUTATION : NONE")
print("PRODUCTION       : NONE")
print("GIT PUSH         : NONE")
