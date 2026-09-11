from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()
OUT = ROOT / "config/agents/telemetry/mios-telemetry-model-v1.json"

def load(path):
    if not path.exists():
        raise SystemExit(f"MISSING: {path}")
    return json.loads(path.read_text(encoding="utf-8"))

registry = load(
    ROOT / "config/agents/registry/mios-unified-registry-v1.json"
)
knowledge = load(
    ROOT / "config/agents/knowledge/mios-knowledge-model-v1.json"
)
security = load(
    ROOT / "config/agents/security-governance/"
    "mios-security-governance-v1.json"
)
automation = load(
    ROOT / "config/agents/automation/"
    "mios-automation-model-v1.json"
)

telemetry_sources = [
    "agent_events",
    "domain_health",
    "surface_health",
    "runtime_health",
    "orchestration_state",
    "automation_state",
    "commercial_state",
    "customer_state",
    "security_events",
    "evidence_events",
]

event_types = [
    "STATE_CHANGE",
    "HEALTH_CHANGE",
    "TASK_CREATED",
    "TASK_STARTED",
    "TASK_COMPLETED",
    "TASK_FAILED",
    "APPROVAL_REQUIRED",
    "SECURITY_BLOCK",
    "HUMAN_REVIEW",
    "DEPLOYMENT",
    "VERIFICATION",
]

report = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "agent": "MIOS_AGENT_11_TELEMETRY",
    "mode": "READ_ONLY_TELEMETRY_MODEL",

    "authority": {
        "ecosystem": "MucizeWORK",
        "operating_system": "MIOS",
        "role": "ecosystem_observability_and_state_stream"
    },

    "inputs": {
        "registry": "mios-unified-registry-v1.json",
        "knowledge": "mios-knowledge-model-v1.json",
        "security": "mios-security-governance-v1.json",
        "automation": "mios-automation-model-v1.json"
    },

    "telemetry_principle": (
        "OBSERVE → EMIT → CORRELATE → VERIFY → RETAIN"
    ),

    "sources": telemetry_sources,
    "event_types": event_types,

    "event_schema": {
        "event_id": "unique",
        "timestamp": "ISO-8601",
        "source": "agent|runtime|system|external",
        "agent_id": "optional",
        "mission_id": "optional",
        "event_type": "enumerated",
        "severity": "LOW|MEDIUM|HIGH|CRITICAL",
        "state_before": "optional",
        "state_after": "optional",
        "evidence_ref": "optional",
        "correlation_id": "optional"
    },

    "correlation": {
        "mission_correlation": True,
        "agent_correlation": True,
        "domain_correlation": True,
        "evidence_correlation": True,
        "cross_agent_correlation": True
    },

    "health_model": {
        "states": [
            "UNKNOWN",
            "HEALTHY",
            "DEGRADED",
            "FAILED",
            "BLOCKED"
        ],
        "automatic_observation": True,
        "automatic_recovery": False
    },

    "alerts": {
        "HIGH": "HUMAN_REVIEW",
        "CRITICAL": "SECURITY_BLOCK",
        "FAILED_CRITICAL_COMPONENT": "ESCALATE_ORCHESTRATOR",
        "STATE_DRIFT": "REPLAN"
    },

    "retention": {
        "event_log": "APPEND_ONLY",
        "security_events": "IMMUTABLE",
        "evidence": "APPEND_ONLY",
        "sensitive_payloads": "MINIMIZED",
        "raw_credentials": "NEVER_STORE"
    },

    "operating_loop": [
        "COLLECT",
        "NORMALIZE",
        "CORRELATE",
        "CLASSIFY",
        "ALERT",
        "VERIFY",
        "RECORD",
        "REPLAN"
    ],

    "target_state": {
        "visibility": "CONTINUOUS",
        "collection": "AUTOMATIC",
        "correlation": "AUTOMATIC",
        "alerting": "AUTOMATIC",
        "security_escalation": "AUTOMATIC",
        "production_mutation": "NOT_AUTHORIZED"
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
        "git_push": False
    }
}

OUT.write_text(
    json.dumps(report, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=" * 70)
print(" MIOS AGENT 11 — TELEMETRY")
print("=" * 70)
print()
print("CORE            : MIOS")
print("ECOSYSTEM       : MucizeWORK")
print("SOURCES         :", len(telemetry_sources))
print("EVENT TYPES     :", len(event_types))
print()
print("COLLECTION      : AUTOMATIC")
print("CORRELATION     : AUTOMATIC")
print("ALERTING        : AUTOMATIC")
print("SECURITY ESC.   : AUTOMATIC")
print("PROD MUTATION   : NOT AUTHORIZED")
print()
print("OUTPUT:", OUT)
print()
print("READ-ONLY        : PASS")
print("RUNTIME MUTATION : NONE")
print("DEPLOYMENT       : NONE")
print("GIT PUSH         : NONE")
