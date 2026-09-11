from pathlib import Path
import json
import re
from datetime import datetime, timezone

ROOT = Path.cwd()

def load(path):
    p = ROOT / path
    if not p.exists():
        return {}
    try:
        return json.loads(p.read_text(encoding="utf-8"))
    except Exception:
        return {}

org = load("config/ecosystem/organization/mios-ecosystem-organization-v1.json")
canonical = load("config/ecosystem/canonical_ecosystem.json")
surface = load("config/agents/domain-intelligence/physical-surface-map-v1.json")
live = load("config/agents/domain-intelligence/live-domain-verification-v1.json")
inventory = load("config/agents/domain-intelligence/domain-operational-inventory-v1.json")
discovery = load("config/agents/ecosystem-discovery/output/ecosystem-inventory.json")
apps = load("config/agents/ecosystem-discovery/output/application-discovery.json")
services = load("config/agents/ecosystem-discovery/output/service-discovery.json")

domains = canonical.get("domains", [])
products = canonical.get("products", [])

def items(data, keys):
    if isinstance(data, list):
        return data
    if isinstance(data, dict):
        for k in keys:
            if isinstance(data.get(k), list):
                return data[k]
    return []

surface_items = items(
    surface,
    ["domains", "surfaces", "items", "domain_surface_matrix"]
)

live_items = items(
    live,
    ["domains", "results", "items", "verification"]
)

inventory_items = items(
    inventory,
    ["domains", "inventory", "items"]
)

app_items = items(apps, ["applications", "apps", "items"])
service_items = items(services, ["services", "items"])

surface_by_domain = {
    x.get("domain"): x for x in surface_items
    if isinstance(x, dict) and x.get("domain")
}

live_by_domain = {
    x.get("domain"): x for x in live_items
    if isinstance(x, dict) and x.get("domain")
}

inventory_by_domain = {
    x.get("domain"): x for x in inventory_items
    if isinstance(x, dict) and x.get("domain")
}

def classify(domain):
    s = surface_by_domain.get(domain, {})
    l = live_by_domain.get(domain, {})
    inv = inventory_by_domain.get(domain, {})

    http = str(
        l.get("http_status",
        l.get("http",
        l.get("status", "")))
    )

    dns = l.get("dns")
    if dns is None:
        dns = l.get("dns_resolved")

    html = s.get("html")
    js = s.get("js")
    css = s.get("css")
    panel = s.get("panel")
    backend = s.get("backend")

    if http in ("200", "HTTP_200", "LIVE"):
        return "READY"

    if http in ("404", "HTTP_404"):
        return "INCOMPLETE"

    if dns is False:
        return "MISSING"

    if html is True and dns is not False:
        return "INCOMPLETE"

    if inv:
        return "INCOMPLETE"

    return "UNVERIFIED"

states = []

for product in products:
    pname = product.get("name")
    ptype = product.get("type")
    prole = product.get("role")

    for domain in product.get("domains", []):
        s = surface_by_domain.get(domain, {})
        l = live_by_domain.get(domain, {})
        inv = inventory_by_domain.get(domain, {})

        state = classify(domain)

        if state == "READY":
            action = "NO_ACTION"
            priority = "P3"
        elif state == "MISSING":
            action = "DISCOVER_DNS_CONFIGURATION"
            priority = "P1"
        elif state == "INCOMPLETE":
            action = "DISCOVER_MISSING_SURFACE_COMPONENTS"
            priority = "P1"
        else:
            action = "VERIFY_ORIGIN_AND_SURFACE"
            priority = "P2"

        states.append({
            "domain": domain,
            "product": pname,
            "product_type": ptype,
            "product_role": prole,
            "state": state,
            "priority": priority,
            "recommended_action": action,
            "evidence": {
                "surface": s,
                "live": l,
                "inventory": inv
            },
            "mutation_allowed": False,
            "requires_approval": action != "NO_ACTION"
        })

counts = {}
for x in states:
    counts[x["state"]] = counts.get(x["state"], 0) + 1

result = {
    "schema": "MIOS_ECOSYSTEM_SURFACE_STATE_V1",
    "generated_at": datetime.now(timezone.utc).isoformat(),

    "authority": {
        "operating_system": "MIOS",
        "ecosystem": "MucizeWORK"
    },

    "purpose": (
        "Classify the known ecosystem surfaces into operational states "
        "using canonical, physical-surface and live-domain evidence."
    ),

    "classification": {
        "READY": "Known surface is operationally reachable.",
        "INCOMPLETE": "Surface exists but requires further completion or origin discovery.",
        "MISSING": "Required domain or surface component is absent.",
        "BLOCKED": "Known operation is blocked by a mutation/security boundary.",
        "UNVERIFIED": "Evidence is insufficient for operational classification."
    },

    "summary": {
        "products": len(products),
        "canonical_domains": len(domains),
        "classified_domains": len(states),
        "states": counts
    },

    "surfaces": states,

    "ecosystem_discovery": {
        "loaded": bool(discovery),
        "applications_loaded": bool(apps),
        "services_loaded": bool(services)
    },

    "mutation_policy": {
        "classification_only": True,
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
        "git_push": False
    },

    "next_phase": {
        "name": "SURFACE_ACTION_PLANNING",
        "objective": (
            "Convert classified ecosystem states into ordered work "
            "without modifying production."
        )
    }
}

OUT = ROOT / "config/ecosystem/organization/mios-surface-state-v1.json"
OUT.write_text(
    json.dumps(result, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=" * 70)
print(" MIOS — ECOSYSTEM SURFACE STATE")
print("=" * 70)
print("PRODUCTS           :", len(products))
print("DOMAINS            :", len(domains))
print("CLASSIFIED         :", len(states))

for key in ("READY", "INCOMPLETE", "MISSING", "BLOCKED", "UNVERIFIED"):
    print(f"{key:<19}:", counts.get(key, 0))

print()
print("CLASSIFICATION     : READY")
print("MUTATION           : NONE")
print("PRODUCTION         : LOCKED")
print("OUTPUT             :", OUT)
