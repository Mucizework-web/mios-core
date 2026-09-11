from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()

INV = ROOT / "config/agents/domain-intelligence/domain-operational-inventory-v1.json"
OUT = ROOT / "config/agents/surface-provisioning/surface-provisioning-plan-v1.json"

data = json.loads(INV.read_text(encoding="utf-8"))

plans = []

for d in data["domains"]:
    domain = d["domain"]
    product = d["product"]
    state = d["physical_state"]

    roots = d.get("document_root_candidates", [])
    nginx = d.get("nginx_candidates", [])

    if state == "LIVE":
        disposition = "PRESERVE_AND_INTEGRATE"
    elif state == "DNS_MISSING":
        disposition = "DNS_PREPARATION_REQUIRED"
    elif state == "DNS_OK_ORIGIN_SURFACE_404":
        disposition = "RECOVER_ORIGIN_SURFACE"
    else:
        disposition = "VERIFY_ORIGIN_BEFORE_PROVISIONING"

    plans.append({
        "domain": domain,
        "product": product,
        "current_state": state,
        "physical_roots": roots,
        "nginx_evidence": nginx,
        "proposed_disposition": disposition,

        "surface_layers": {
            "html": "DISCOVER",
            "css": "DISCOVER",
            "javascript": "DISCOVER",
            "api": "DISCOVER",
            "panel": "DISCOVER",
            "backend": "DISCOVER"
        },

        "miOS_role": {
            "domain_registry": "CONNECTED",
            "product_mapping": "CONNECTED",
            "runtime": "PENDING",
            "commercial": "PENDING",
            "billing": "PENDING",
            "entitlement": "PENDING"
        },

        "mutation": {
            "html": "APPROVAL_REQUIRED",
            "nginx": "APPROVAL_REQUIRED",
            "dns": "APPROVAL_REQUIRED",
            "deployment": "APPROVAL_REQUIRED"
        }
    })

report = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "agent": "MIOS_AGENT_02_SURFACE_PROVISIONING",
    "mode": "READ_ONLY_SURFACE_PLANNING",

    "objective": (
        "Map each canonical domain to its existing physical surface "
        "and prepare a controlled provisioning plan."
    ),

    "domain_count": len(plans),

    "plans": plans,

    "next_stage": {
        "name": "SURFACE_IMPLEMENTATION",
        "requires_human_approval": True,
        "sequence": [
            "discover_existing_surface",
            "classify_product_role",
            "prepare_content",
            "prepare_application",
            "prepare_api_binding",
            "prepare_panel_binding",
            "approval",
            "deploy",
            "verify",
            "evidence"
        ]
    },

    "safety": {
        "html_modified": False,
        "css_modified": False,
        "javascript_modified": False,
        "dns_modified": False,
        "nginx_modified": False,
        "services_restarted": False,
        "production_deployed": False,
        "git_pushed": False
    }
}

OUT.write_text(
    json.dumps(report, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=" * 70)
print(" MIOS AGENT 02 — SURFACE PROVISIONING")
print("=" * 70)
print()
print("DOMAINS :", len(plans))
print()

for p in plans:
    print(
        f'{p["domain"]:38} | '
        f'{p["product"]:15} | '
        f'{p["current_state"]:32} | '
        f'{p["proposed_disposition"]}'
    )

print()
print("OUTPUT:", OUT)
print()
print("HTML       : NOT MODIFIED")
print("CSS        : NOT MODIFIED")
print("JS         : NOT MODIFIED")
print("DNS        : NOT MODIFIED")
print("NGINX      : NOT MODIFIED")
print("DEPLOYMENT : NOT PERFORMED")
print("RESTART    : NOT PERFORMED")
print("GIT PUSH   : NOT PERFORMED")
