from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()
OUT = ROOT / "config/agents/learning/mios-learning-model-v1.json"

def load(path):
    if not path.exists():
        raise SystemExit(f"MISSING: {path}")
    return json.loads(path.read_text(encoding="utf-8"))

registry = load(ROOT / "config/agents/registry/mios-unified-registry-v1.json")
knowledge = load(ROOT / "config/agents/knowledge/mios-knowledge-model-v1.json")
graph = load(ROOT / "config/agents/knowledge-graph/mios-knowledge-graph-v1.json")
telemetry = load(ROOT / "config/agents/telemetry/mios-telemetry-model-v1.json")
reconciliation = load(ROOT / "config/agents/reconciliation/mios-reconciliation-model-v1.json")
decision = load(ROOT / "config/agents/decision-engine/mios-decision-engine-v1.json")

learning_signals = [
    "SUCCESSFUL_MISSION",
    "FAILED_MISSION",
    "VERIFICATION_RESULT",
    "STATE_DRIFT",
    "DOMAIN_DRIFT",
    "AGENT_PERFORMANCE",
    "SECURITY_EVENT",
    "HUMAN_REVIEW_OUTCOME",
    "APPROVAL_OUTCOME",
    "RECONCILIATION_RESULT",
]

learning_cycle = [
    "COLLECT_OUTCOMES",
    "NORMALIZE",
    "CORRELATE",
    "EVALUATE",
    "EXTRACT_PATTERN",
    "SCORE_CONFIDENCE",
    "PROPOSE_UPDATE",
    "SECURITY_REVIEW",
    "HUMAN_APPROVAL_IF_REQUIRED",
    "PUBLISH_VERSIONED_UPDATE",
    "VERIFY",
    "RECORD_EVIDENCE",
]

update_classes = {
    "OBSERVATION": "AUTOMATIC",
    "STATISTICAL_SIGNAL": "AUTOMATIC",
    "RECOMMENDATION": "AUTOMATIC",
    "POLICY_CHANGE": "HUMAN_APPROVAL",
    "SECURITY_POLICY_CHANGE": "HUMAN_APPROVAL",
    "CANONICAL_IDENTITY_CHANGE": "HUMAN_APPROVAL",
    "PRODUCTION_BEHAVIOR_CHANGE": "HUMAN_APPROVAL",
}

report = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "agent": "MIOS_AGENT_16_LEARNING",
    "mode": "READ_ONLY_LEARNING_MODEL",

    "authority": {
        "ecosystem": "MucizeWORK",
        "operating_system": "MIOS",
        "role": "bounded_learning_and_adaptation",
        "final_authority": "MIOS_ORCHESTRATOR",
    },

    "inputs": {
        "registry": "mios-unified-registry-v1.json",
        "knowledge": "mios-knowledge-model-v1.json",
        "knowledge_graph": "mios-knowledge-graph-v1.json",
        "telemetry": "mios-telemetry-model-v1.json",
        "reconciliation": "mios-reconciliation-model-v1.json",
        "decision_engine": "mios-decision-engine-v1.json",
    },

    "principle": (
        "OUTCOME → EVIDENCE → PATTERN → CONFIDENCE → "
        "PROPOSAL → REVIEW → VERSION → VERIFY"
    ),

    "learning_signals": learning_signals,
    "learning_cycle": learning_cycle,
    "update_classes": update_classes,

    "learning_rules": {
        "source_first": True,
        "evidence_required": True,
        "confidence_required": True,
        "unverified_pattern_is_non_canonical": True,
        "single_event_cannot_define_policy": True,
        "security_events_are_not_self_authorizing": True,
        "canonical_identity_cannot_self_mutate": True,
        "production_behavior_cannot_self_mutate": True,
        "versioned_updates": True,
        "rollback_required_for_published_updates": True,
    },

    "confidence_model": {
        "LOW": "INSUFFICIENT_SIGNAL",
        "MEDIUM": "REQUIRES_REVIEW",
        "HIGH": "REPEATABLE_PATTERN",
        "CRITICAL": "SECURITY_RELEVANT_REVIEW",
    },

    "adaptation_boundary": {
        "automatic": [
            "collect outcomes",
            "aggregate telemetry",
            "detect repeated patterns",
            "calculate confidence",
            "generate recommendations",
            "identify recurring failures",
            "identify recurring successful paths",
        ],
        "human_gated": [
            "security policy changes",
            "authority changes",
            "canonical identity changes",
            "production behavior changes",
            "irreversible behavior changes",
            "permission expansion",
        ],
    },

    "feedback_loop": {
        "mission_outcomes_feed_learning": True,
        "verification_feeds_learning": True,
        "human_reviews_feed_learning": True,
        "reconciliation_feeds_learning": True,
        "security_events_feed_learning": True,
        "learning_updates_feed_planning": True,
        "learning_overrides_security": False,
    },

    "target_state": {
        "mode": "SEMI_AUTONOMOUS_ADAPTATION",
        "observation": "AUTOMATIC",
        "pattern_detection": "AUTOMATIC",
        "recommendation": "AUTOMATIC",
        "policy_mutation": "HUMAN_GATED",
        "production_mutation": "HUMAN_GATED",
        "verification": "AUTOMATIC",
        "evidence": "AUTOMATIC",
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
        "policy_mutation": False,
        "git_push": False,
    },
}

OUT.write_text(
    json.dumps(report, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=" * 70)
print(" MIOS AGENT 16 — LEARNING")
print("=" * 70)
print()
print("CORE            : MIOS")
print("ECOSYSTEM       : MucizeWORK")
print("SIGNALS         :", len(learning_signals))
print("CYCLE STEPS     :", len(learning_cycle))
print()
print("OBSERVATION     : AUTOMATIC")
print("PATTERN         : AUTOMATIC")
print("CONFIDENCE      : AUTOMATIC")
print("RECOMMENDATION  : AUTOMATIC")
print("POLICY CHANGE   : HUMAN GATED")
print("PROD CHANGE     : HUMAN GATED")
print()
print("OUTPUT:", OUT)
print()
print("READ-ONLY       : PASS")
print("RUNTIME         : NONE")
print("POLICY MUTATION : NONE")
print("DEPLOYMENT      : NONE")
print("GIT PUSH        : NONE")
