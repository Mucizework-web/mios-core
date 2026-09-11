from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()

state_path = ROOT / "config/ecosystem/organization/mios-surface-state-v1.json"
state = json.loads(state_path.read_text(encoding="utf-8"))

actions = []

for item in state["surfaces"]:
    s = item["state"]

    if s == "READY":
        continue

    if s == "MISSING":
        objective = "Resolve DNS configuration and verify origin"
        action = "DNS_CONFIGURATION_REQUIRED"
        priority = 1
    elif s == "INCOMPLETE":
        objective = "Discover origin and document root"
        action = "ORIGIN_AND_DOCUMENT_ROOT_DISCOVERY_REQUIRED"
        priority = 1
    elif s == "UNVERIFIED":
        objective = "Verify TLS, HTTP reachability and origin surface"
        action = "ORIGIN_TLS_AND_HTTP_SURFACE_DISCOVERY_REQUIRED"
        priority = 1
    else:
        objective = "Review blocked surface"
        action = "MANUAL_REVIEW_REQUIRED"
        priority = 1

    actions.append({
        "domain": item["domain"],
        "product": item.get("product", "UNKNOWN"),
        "state": s,
        "priority": priority,
        "objective": objective,
        "action": action,
        "execution": "GATED",
        "mutation_allowed": False,
        "approval_required": True
    })

actions.sort(key=lambda x: (x["priority"], x["domain"]))

payload = {
    "schema": "MIOS_SURFACE_ACTION_QUEUE_V1",
    "generated_at": datetime.now(timezone.utc).isoformat(),

    "authority": {
        "operating_system": "MIOS",
        "ecosystem": "MucizeWORK"
    },

    "source": str(state_path.relative_to(ROOT)),

    "summary": {
        "total_domains": state["summary"]["classified_domains"],
        "ready": sum(
            1 for x in state["surfaces"]
            if x["state"] == "READY"
        ),
        "actionable": len(actions),
        "requires_discovery": sum(
            1 for x in actions
            if x["action"] != "DNS_CONFIGURATION_REQUIRED"
        ),
        "requires_dns": sum(
            1 for x in actions
            if x["action"] == "DNS_CONFIGURATION_REQUIRED"
        )
    },

    "queue": actions,

    "execution_policy": {
        "observe": "AUTOMATIC",
        "discover": "AUTOMATIC",
        "analyze": "AUTOMATIC",
        "decide": "BOUNDED",
        "plan": "AUTOMATIC",
        "execute": "GATED",
        "verify": "AUTOMATIC",
        "reconcile": "AUTOMATIC"
    },

    "mutation_gates": {
        "dns": "APPROVAL_REQUIRED",
        "html": "APPROVAL_REQUIRED",
        "nginx": "APPROVAL_REQUIRED",
        "deployment": "APPROVAL_REQUIRED",
        "service_restart": "APPROVAL_REQUIRED",
        "privilege_expansion": "HUMAN_REVIEW"
    },

    "safety": {
        "runtime_mutation": False,
        "dns_mutation": False,
        "html_mutation": False,
        "nginx_mutation": False,
        "deployment": False,
        "service_restart": False,
        "database_mutation": False,
        "financial_execution": False,
        "git_push": False
    }
}

out = (
    ROOT
    / "config/ecosystem/action-engine/"
    "mios-surface-action-queue-v1.json"
)

out.write_text(
    json.dumps(payload, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=" * 70)
print(" MIOS — SURFACE ACTION ENGINE")
print("=" * 70)
print("TOTAL DOMAINS      :", payload["summary"]["total_domains"])
print("READY              :", payload["summary"]["ready"])
print("ACTIONABLE         :", payload["summary"]["actionable"])
print("DISCOVERY REQUIRED :", payload["summary"]["requires_discovery"])
print("DNS REQUIRED       :", payload["summary"]["requires_dns"])
print()
print("QUEUE              : GENERATED")
print("EXECUTION          : GATED")
print("MUTATION           : NONE")
print("PRODUCTION         : LOCKED")
print("OUTPUT             :", out)
