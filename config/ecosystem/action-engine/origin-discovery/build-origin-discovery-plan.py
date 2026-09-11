from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()

state = json.loads(
    (
        ROOT
        / "config/ecosystem/organization/mios-surface-state-v1.json"
    ).read_text(encoding="utf-8")
)

queue = json.loads(
    (
        ROOT
        / "config/ecosystem/action-engine/"
        "mios-surface-action-queue-v1.json"
    ).read_text(encoding="utf-8")
)

plans = []

for item in queue["queue"]:
    domain = item["domain"]
    action = item["action"]

    if action == "DNS_CONFIGURATION_REQUIRED":
        steps = [
            "VERIFY_DNS_RECORDS",
            "IDENTIFY_EXPECTED_ORIGIN",
            "COMPARE_HOSTING_CONFIGURATION",
            "PREPARE_DNS_CHANGE_PROPOSAL"
        ]
        category = "DNS"
    elif action == "ORIGIN_AND_DOCUMENT_ROOT_DISCOVERY_REQUIRED":
        steps = [
            "IDENTIFY_ORIGIN",
            "IDENTIFY_DOCUMENT_ROOT",
            "INSPECT_EXISTING_WEB_ASSETS",
            "MAP_PRODUCT_SURFACE",
            "PREPARE_SURFACE_COMPLETION_PLAN"
        ]
        category = "ORIGIN"
    else:
        steps = [
            "VERIFY_DNS",
            "VERIFY_TLS",
            "VERIFY_HTTP",
            "IDENTIFY_ORIGIN",
            "IDENTIFY_DOCUMENT_ROOT",
            "INSPECT_WEB_SURFACE",
            "PREPARE_SURFACE_COMPLETION_PLAN"
        ]
        category = "ORIGIN_TLS_HTTP"

    plans.append({
        "sequence": len(plans) + 1,
        "domain": domain,
        "product": item["product"],
        "current_state": item["state"],
        "category": category,
        "objective": item["objective"],
        "discovery_steps": steps,
        "execution": "READ_ONLY",
        "mutation_allowed": False,
        "approval_required_for_mutation": True
    })

output = {
    "schema": "MIOS_ORIGIN_DISCOVERY_PLAN_V1",
    "generated_at": datetime.now(timezone.utc).isoformat(),

    "authority": {
        "operating_system": "MIOS",
        "ecosystem": "MucizeWORK"
    },

    "purpose": (
        "Determine origin, TLS, HTTP and document-root state "
        "for actionable ecosystem domains before any mutation."
    ),

    "input": {
        "surface_state": "config/ecosystem/organization/mios-surface-state-v1.json",
        "action_queue": (
            "config/ecosystem/action-engine/"
            "mios-surface-action-queue-v1.json"
        )
    },

    "summary": {
        "domains_to_discover": len(plans),
        "dns_targets": sum(
            1 for x in plans if x["category"] == "DNS"
        ),
        "origin_targets": sum(
            1 for x in plans if x["category"] == "ORIGIN"
        ),
        "origin_tls_http_targets": sum(
            1 for x in plans
            if x["category"] == "ORIGIN_TLS_HTTP"
        )
    },

    "plans": plans,

    "mutation_policy": {
        "dns": "APPROVAL_REQUIRED",
        "html": "APPROVAL_REQUIRED",
        "nginx": "APPROVAL_REQUIRED",
        "deployment": "APPROVAL_REQUIRED",
        "service_restart": "APPROVAL_REQUIRED",
        "privilege_expansion": "HUMAN_REVIEW"
    },

    "safety": {
        "dns_mutation": False,
        "html_mutation": False,
        "nginx_mutation": False,
        "deployment": False,
        "service_restart": False,
        "database_mutation": False,
        "git_push": False
    }
}

out = (
    ROOT
    / "config/ecosystem/action-engine/origin-discovery/"
    "mios-origin-discovery-plan-v1.json"
)

out.write_text(
    json.dumps(output, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=" * 70)
print(" MIOS — ORIGIN DISCOVERY PLANNER")
print("=" * 70)
print("DOMAINS TO DISCOVER :", len(plans))
print("DNS TARGETS         :", output["summary"]["dns_targets"])
print("ORIGIN TARGETS      :", output["summary"]["origin_targets"])
print(
    "ORIGIN/TLS/HTTP     :",
    output["summary"]["origin_tls_http_targets"]
)
print()
print("DISCOVERY            : READY")
print("MUTATION             : NONE")
print("PRODUCTION           : LOCKED")
print("OUTPUT               :", out)
