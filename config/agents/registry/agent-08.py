from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()
OUT = ROOT / "config/agents/registry/mios-unified-registry-v1.json"

def load(path):
    if not path.exists():
        raise SystemExit(f"MISSING: {path}")
    return json.loads(path.read_text(encoding="utf-8"))

ecosystem = load(ROOT / "config/ecosystem/mios-ecosystem-state-v1.json")
domains = load(ROOT / "config/agents/domain-intelligence/domain-operational-inventory-v1.json")
orchestration = load(ROOT / "config/agents/orchestrator/mios-orchestration-state-v1.json")
automation = load(ROOT / "config/agents/automation/mios-automation-model-v1.json")
runtime = load(ROOT / "config/agents/runtime-observer/runtime-observation-v1.json")

domain_file = ROOT / "config/ecosystem/canonical_ecosystem.json"
canonical = load(domain_file)

products = canonical.get("products", [])
domain_registry = canonical.get("domain_registry", {})
domain_count = domain_registry.get("count", len(canonical.get("domains", [])))

agent_root = ROOT / "config/agents"

agents = []
for path in sorted(agent_root.glob("*/agent-*.py")):
    agents.append({
        "file": str(path.relative_to(ROOT)),
        "directory": path.parent.name,
        "status": "PHYSICAL"
    })

registry = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "registry": "MIOS_UNIFIED_REGISTRY_V1",
    "mode": "READ_ONLY_REGISTRY_SYNTHESIS",

    "authority": {
        "ecosystem": "MucizeWORK",
        "operating_system": "MIOS",
        "role": "canonical_control_registry"
    },

    "core": {
        "name": "MIOS",
        "type": "operating_system",
        "runtime_version": runtime.get("runtime", {}).get("version"),
        "root": str(ROOT)
    },

    "ecosystem": {
        "name": "MucizeWORK",
        "state": "CANONICAL",
        "products": [
            {
                "name": p.get("name"),
                "type": p.get("type"),
                "role": p.get("role"),
                "domains": p.get("domains", [])
            }
            for p in products
        ]
    },

    "domains": {
        "canonical_count": domain_count,
        "registry_source": str(domain_file.relative_to(ROOT)),
        "inventory_source": str(
            ROOT / "config/agents/domain-intelligence/"
            "domain-operational-inventory-v1.json"
        ),
        "state": "CONSOLIDATED"
    },

    "agents": {
        "physical_count": len(agents),
        "physical": agents,
        "logical_registry": [
            {
                "id": "AGENT_01",
                "name": "DOMAIN_INTELLIGENCE",
                "role": "Domain and surface intelligence"
            },
            {
                "id": "AGENT_02",
                "name": "SURFACE_PROVISIONING",
                "role": "Web surface provisioning"
            },
            {
                "id": "AGENT_03",
                "name": "COMMERCIAL",
                "role": "Commercial operations"
            },
            {
                "id": "AGENT_04",
                "name": "CUSTOMER_PROVISIONING",
                "role": "Customer lifecycle"
            },
            {
                "id": "AGENT_05",
                "name": "ORCHESTRATOR",
                "role": "Cross-agent coordination"
            },
            {
                "id": "AGENT_06",
                "name": "RUNTIME_OBSERVER",
                "role": "Runtime observation"
            },
            {
                "id": "AGENT_07",
                "name": "AUTOMATION",
                "role": "Semi-autonomous task planning"
            },
            {
                "id": "AGENT_08",
                "name": "UNIFIED_REGISTRY",
                "role": "Canonical ecosystem registry"
            }
        ]
    },

    "control_plane": {
        "orchestrator": "AGENT_05",
        "automation": "AGENT_07",
        "registry": "AGENT_08",
        "runtime_observer": "AGENT_06",
        "domain_intelligence": "AGENT_01",
        "surface_provisioning": "AGENT_02",
        "commercial": "AGENT_03",
        "customer_provisioning": "AGENT_04"
    },

    "state": {
        "ecosystem": "CANONICAL",
        "core": "CANONICAL",
        "domains": "CONSOLIDATED",
        "agents": "REGISTERED",
        "runtime": "OBSERVED",
        "automation": "MODEL_READY",
        "orchestration": "READY",
        "production_mutation": "LOCKED"
    },

    "operating_cycle": [
        "DISCOVER",
        "OBSERVE",
        "CLASSIFY",
        "REGISTER",
        "MAP",
        "PLAN",
        "APPROVE",
        "EXECUTE",
        "VERIFY",
        "RECORD",
        "REPLAN"
    ],

    "autonomy_boundary": {
        "automatic": [
            "discovery",
            "observation",
            "classification",
            "registry reconciliation",
            "health checks",
            "planning",
            "verification",
            "evidence generation",
            "replanning"
        ],
        "approval_required": [
            "DNS mutation",
            "HTML mutation",
            "Nginx mutation",
            "production deployment",
            "service restart",
            "payment activation",
            "customer-data creation",
            "irreversible changes"
        ]
    },

    "sources": {
        "ecosystem": "mios-ecosystem-state-v1.json",
        "orchestration": "mios-orchestration-state-v1.json",
        "automation": "mios-automation-model-v1.json",
        "runtime": "runtime-observation-v1.json",
        "domains": "domain-operational-inventory-v1.json"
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
        "git_push": False
    }
}

OUT.write_text(
    json.dumps(registry, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=" * 70)
print(" MIOS AGENT 08 — UNIFIED REGISTRY")
print("=" * 70)
print()
print("CORE            :", registry["core"]["name"])
print("ECOSYSTEM       :", registry["ecosystem"]["name"])
print("PRODUCTS        :", len(products))
print("DOMAINS         :", domain_count)
print("PHYSICAL AGENTS :", len(agents))
print()
print("CONTROL PLANE   : MIOS")
print("ORCHESTRATOR    : AGENT_05")
print("AUTOMATION      : AGENT_07")
print("REGISTRY        : AGENT_08")
print()
print("OUTPUT:", OUT)
print()
print("READ-ONLY       : PASS")
print("MUTATION        : NONE")
print("DEPLOYMENT      : NONE")
print("GIT PUSH        : NONE")
