from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()
OUT = ROOT / "config/agents/automation/mios-automation-model-v1.json"

def load(path):
    if not path.exists():
        raise SystemExit(f"MISSING: {path}")
    return json.loads(path.read_text(encoding="utf-8"))

ecosystem = load(
    ROOT / "config/ecosystem/mios-ecosystem-state-v1.json"
)

orchestration = load(
    ROOT / "config/agents/orchestrator/mios-orchestration-state-v1.json"
)

runtime = load(
    ROOT / "config/agents/runtime-observer/runtime-observation-v1.json"
)

domain_inventory = load(
    ROOT / "config/agents/domain-intelligence/"
    "domain-operational-inventory-v1.json"
)

commercial = load(
    ROOT / "config/agents/commercial/"
    "commercial-operating-model-v1.json"
)

provisioning = load(
    ROOT / "config/agents/customer-provisioning/"
    "customer-provisioning-model-v1.json"
)

tasks = [
    {
        "id": "AUTO-01",
        "name": "DOMAIN_HEALTH_SCAN",
        "owner": "AGENT_01",
        "frequency": "PERIODIC",
        "input": "domain-operational-inventory",
        "output": "domain-health-state",
        "automation": "ALLOWED",
        "mutation": False,
    },
    {
        "id": "AUTO-02",
        "name": "SURFACE_DRIFT_SCAN",
        "owner": "AGENT_02",
        "frequency": "PERIODIC",
        "input": "domain-health-state",
        "output": "surface-drift-report",
        "automation": "ALLOWED",
        "mutation": False,
    },
    {
        "id": "AUTO-03",
        "name": "COMMERCIAL_STATE_RECONCILIATION",
        "owner": "AGENT_03",
        "frequency": "PERIODIC",
        "input": "commercial-state",
        "output": "commercial-drift-report",
        "automation": "ALLOWED",
        "mutation": False,
    },
    {
        "id": "AUTO-04",
        "name": "CUSTOMER_PROVISIONING_CHECK",
        "owner": "AGENT_04",
        "frequency": "EVENT",
        "input": "identity-entitlement-workspace",
        "output": "provisioning-plan",
        "automation": "PLANNING_ONLY",
        "mutation": False,
    },
    {
        "id": "AUTO-05",
        "name": "RUNTIME_HEALTH_OBSERVATION",
        "owner": "AGENT_06",
        "frequency": "PERIODIC",
        "input": "MIOS runtime",
        "output": "runtime-state",
        "automation": "ALLOWED",
        "mutation": False,
    },
    {
        "id": "AUTO-06",
        "name": "ORCHESTRATION_REPLAN",
        "owner": "AGENT_05",
        "frequency": "ON_STATE_CHANGE",
        "input": "all agent states",
        "output": "next-action-plan",
        "automation": "ALLOWED",
        "mutation": False,
    },
    {
        "id": "AUTO-07",
        "name": "HTML_DEPLOYMENT",
        "owner": "AGENT_02",
        "frequency": "APPROVAL_EVENT",
        "input": "approved surface plan",
        "output": "deployed surface",
        "automation": "APPROVAL_REQUIRED",
        "mutation": True,
    },
    {
        "id": "AUTO-08",
        "name": "DNS_MUTATION",
        "owner": "AGENT_01",
        "frequency": "APPROVAL_EVENT",
        "input": "approved DNS plan",
        "output": "DNS state",
        "automation": "APPROVAL_REQUIRED",
        "mutation": True,
    },
    {
        "id": "AUTO-09",
        "name": "NGINX_MUTATION",
        "owner": "AGENT_02",
        "frequency": "APPROVAL_EVENT",
        "input": "approved routing plan",
        "output": "routing state",
        "automation": "APPROVAL_REQUIRED",
        "mutation": True,
    },
    {
        "id": "AUTO-10",
        "name": "PAYMENT_ACTIVATION",
        "owner": "AGENT_03",
        "frequency": "APPROVAL_EVENT",
        "input": "merchant credentials",
        "output": "payment state",
        "automation": "APPROVAL_REQUIRED",
        "mutation": True,
    },
]

report = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "agent": "MIOS_AGENT_07_AUTOMATION",
    "mode": "READ_ONLY_AUTOMATION_MODEL",

    "authority": {
        "ecosystem": "MucizeWORK",
        "operating_system": "MIOS",
    },

    "observed": {
        "ecosystem": ecosystem.get("ecosystem", {}),
        "orchestration": orchestration.get("authority", {}),
        "runtime_version": runtime.get("runtime", {}).get("version"),
        "domain_inventory": domain_inventory.get("domain_count"),
        "commercial_products": commercial.get("product_count"),
        "customer_domain_bindings": provisioning.get("domain_count"),
    },

    "automation_principle": (
        "OBSERVE → CLASSIFY → PLAN → APPROVE → EXECUTE → VERIFY → RECORD"
    ),

    "tasks": tasks,

    "automatic_operations": [
        "domain health observation",
        "surface drift detection",
        "commercial reconciliation",
        "runtime observation",
        "state reconciliation",
        "orchestration replanning",
    ],

    "approval_gated_operations": [
        "DNS mutation",
        "HTML deployment",
        "Nginx mutation",
        "service restart",
        "payment activation",
        "customer-data creation",
        "production deployment",
    ],

    "human_override": {
        "security_block": True,
        "critical_failure": True,
        "irreversible_operation": True,
        "production_mutation": True,
    },

    "target_state": {
        "mode": "SEMI_AUTONOMOUS",
        "observation": "AUTOMATIC",
        "classification": "AUTOMATIC",
        "planning": "AUTOMATIC",
        "approval": "HUMAN_GATED",
        "execution": "APPROVED_AUTOMATION",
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
        "git_push": False,
    },
}

OUT.write_text(
    json.dumps(report, ensure_ascii=False, indent=2),
    encoding="utf-8",
)

print("=" * 70)
print(" MIOS AGENT 07 — SEMI-AUTONOMOUS AUTOMATION")
print("=" * 70)
print()
print("AUTOMATIC TASKS :", len([
    x for x in tasks if x["automation"] == "ALLOWED"
]))
print("PLANNING TASKS  :", len([
    x for x in tasks if x["automation"] == "PLANNING_ONLY"
]))
print("APPROVAL GATES  :", len([
    x for x in tasks if x["automation"] == "APPROVAL_REQUIRED"
]))
print()
print("TARGET MODE      : SEMI_AUTONOMOUS")
print("OBSERVE          : AUTOMATIC")
print("CLASSIFY         : AUTOMATIC")
print("PLAN             : AUTOMATIC")
print("APPROVAL         : HUMAN_GATED")
print("EXECUTE          : APPROVED_AUTOMATION")
print("VERIFY           : AUTOMATIC")
print("EVIDENCE         : AUTOMATIC")
print()
print("OUTPUT:", OUT)
print()
print("RUNTIME MUTATION : NONE")
print("DNS              : NONE")
print("NGINX            : NONE")
print("DEPLOYMENT       : NONE")
print("RESTART          : NONE")
print("GIT PUSH         : NONE")
