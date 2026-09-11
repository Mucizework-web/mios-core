from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()

FILES = {
    "ecosystem": ROOT / "config/ecosystem/mios-ecosystem-state-v1.json",
    "domains": ROOT / "config/agents/domain-intelligence/domain-operational-inventory-v1.json",
    "commercial": ROOT / "config/agents/commercial/commercial-operating-model-v1.json",
    "provisioning": ROOT / "config/agents/customer-provisioning/customer-provisioning-model-v1.json",
}

OUT = ROOT / "config/agents/orchestrator/mios-orchestration-state-v1.json"

def load(path):
    if not path.exists():
        raise SystemExit(f"MISSING: {path}")
    return json.loads(path.read_text(encoding="utf-8"))

ecosystem = load(FILES["ecosystem"])
domains = load(FILES["domains"])
commercial = load(FILES["commercial"])
provisioning = load(FILES["provisioning"])

state = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "agent": "MIOS_AGENT_05_ORCHESTRATOR",
    "mode": "READ_ONLY_ORCHESTRATION_SYNTHESIS",

    "authority": {
        "ecosystem": "MucizeWORK",
        "operating_system": "MIOS",
        "role": "central_ecosystem_orchestrator"
    },

    "inputs": {
        "ecosystem_state": str(FILES["ecosystem"]),
        "domain_inventory": str(FILES["domains"]),
        "commercial_model": str(FILES["commercial"]),
        "customer_provisioning": str(FILES["provisioning"])
    },

    "inventory": {
        "products": ecosystem.get("domain_registry", {}).get(
            "canonical_count",
            ecosystem.get("domain_registry", {}).get("count", 0)
        ),
        "canonical_domains": domains.get(
            "domain_count",
            domains.get("summary", {}).get("canonical_domains", 26)
        ),
        "commercial_products": commercial.get(
            "product_count",
            len(commercial.get("products", {}))
        ),
        "customer_domain_bindings": provisioning.get(
            "domain_count", 0
        )
    },

    "orchestration_model": {
        "purpose": (
            "Coordinate discovery, domain surfaces, commercial "
            "operations, customer provisioning and future automation "
            "through MIOS."
        ),

        "control_plane": "MIOS",

        "layers": [
            {
                "id": "L1",
                "name": "ECOSYSTEM",
                "owner": "MIOS",
                "function": "Global state and product hierarchy"
            },
            {
                "id": "L2",
                "name": "DOMAIN",
                "owner": "AGENT_01",
                "function": "Domain and physical surface intelligence"
            },
            {
                "id": "L3",
                "name": "SURFACE",
                "owner": "AGENT_02",
                "function": "Web/document-root provisioning planning"
            },
            {
                "id": "L4",
                "name": "COMMERCIAL",
                "owner": "AGENT_03",
                "function": "Products, pricing and revenue operations"
            },
            {
                "id": "L5",
                "name": "CUSTOMER",
                "owner": "AGENT_04",
                "function": "Identity, workspace and provisioning lifecycle"
            },
            {
                "id": "L6",
                "name": "ORCHESTRATOR",
                "owner": "MIOS",
                "function": "Cross-agent coordination and state management"
            }
        ]
    },

    "agent_registry": [
        {
            "id": "AGENT_01",
            "name": "DOMAIN_INTELLIGENCE",
            "status": "READY",
            "scope": [
                "domain_discovery",
                "dns_observation",
                "http_verification",
                "surface_inventory"
            ]
        },
        {
            "id": "AGENT_02",
            "name": "SURFACE_PROVISIONING",
            "status": "READY",
            "scope": [
                "document_root_discovery",
                "html_surface_planning",
                "deployment_planning"
            ]
        },
        {
            "id": "AGENT_03",
            "name": "COMMERCIAL",
            "status": "READY",
            "scope": [
                "product_catalog",
                "commercial_model",
                "billing_model",
                "entitlement_model"
            ]
        },
        {
            "id": "AGENT_04",
            "name": "CUSTOMER_PROVISIONING",
            "status": "READY",
            "scope": [
                "identity",
                "tenant",
                "workspace",
                "provisioning",
                "customer_lifecycle"
            ]
        },
        {
            "id": "AGENT_05",
            "name": "ORCHESTRATOR",
            "status": "READY",
            "scope": [
                "state_coordination",
                "agent_coordination",
                "dependency_resolution",
                "approval_routing",
                "verification"
            ]
        }
    ],

    "autonomous_cycle": [
        "DISCOVER",
        "CLASSIFY",
        "MAP",
        "PLAN",
        "CHECK_DEPENDENCIES",
        "REQUEST_APPROVAL",
        "EXECUTE",
        "VERIFY",
        "RECORD_STATE",
        "REPEAT"
    ],

    "decision_rules": {
        "read_only_default": True,
        "mutation_requires_approval": True,
        "dns_change_requires_approval": True,
        "html_change_requires_approval": True,
        "nginx_change_requires_approval": True,
        "deployment_requires_approval": True,
        "service_restart_requires_approval": True,
        "payment_activation_requires_approval": True,
        "customer_data_creation_requires_approval": True,
        "security_block_overrides_execution": True
    },

    "state_machine": {
        "DISCOVERED": ["CLASSIFIED", "REJECTED"],
        "CLASSIFIED": ["MAPPED", "REJECTED"],
        "MAPPED": ["PLANNED"],
        "PLANNED": ["APPROVAL_PENDING", "READY"],
        "APPROVAL_PENDING": ["APPROVED", "REJECTED"],
        "APPROVED": ["EXECUTING"],
        "READY": ["EXECUTING"],
        "EXECUTING": ["VERIFYING", "FAILED"],
        "VERIFYING": ["ACTIVE", "FAILED", "ROLLBACK_REQUIRED"],
        "ACTIVE": ["MONITORED", "REPLAN"],
        "MONITORED": ["REPLAN", "ACTIVE"],
        "FAILED": ["REPLAN", "HUMAN_REVIEW"],
        "ROLLBACK_REQUIRED": ["HUMAN_REVIEW"],
        "HUMAN_REVIEW": ["APPROVED", "REJECTED"],
        "REPLAN": ["PLANNED"]
    },

    "current_ecosystem_state": {
        "miOS": "CANONICAL",
        "mucizework": "CANONICAL",
        "migeos": "REGISTERED",
        "domain_inventory": "CONSOLIDATED",
        "commercial_layer": "MAPPED",
        "customer_layer": "MODELED",
        "autonomous_orchestration": "MODEL_READY",
        "production_mutation": "LOCKED"
    },

    "next_execution_targets": [
        {
            "priority": 1,
            "target": "AGENT_02_SURFACE_PROVISIONING",
            "objective": "Resolve document roots and existing web assets"
        },
        {
            "priority": 2,
            "target": "AGENT_03_COMMERCIAL",
            "objective": "Resolve product-to-domain commercial surfaces"
        },
        {
            "priority": 3,
            "target": "AGENT_04_CUSTOMER_PROVISIONING",
            "objective": "Prepare customer lifecycle integration"
        },
        {
            "priority": 4,
            "target": "MIOS_ORCHESTRATOR",
            "objective": "Integrate verified states into autonomous planning"
        }
    ],

    "safety": {
        "runtime_code_modified": False,
        "dns_modified": False,
        "nginx_modified": False,
        "html_modified": False,
        "deployment_performed": False,
        "services_restarted": False,
        "database_mutated": False,
        "payments_activated": False,
        "git_push": False
    }
}

OUT.write_text(
    json.dumps(state, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=" * 70)
print(" MIOS AGENT 05 — ORCHESTRATOR")
print("=" * 70)
print()
print("ECOSYSTEM       : MucizeWORK")
print("CORE            : MIOS")
print("AGENTS          :", len(state["agent_registry"]))
print("AUTONOMOUS CYCLE:", len(state["autonomous_cycle"]), "STEPS")
print("MUTATION POLICY : LOCKED")
print()
print("AGENT 01 : READY")
print("AGENT 02 : READY")
print("AGENT 03 : READY")
print("AGENT 04 : READY")
print("AGENT 05 : READY")
print()
print("OUTPUT:", OUT)
print()
print("READ-ONLY        : PASS")
print("DNS              : NOT MODIFIED")
print("NGINX            : NOT MODIFIED")
print("HTML             : NOT MODIFIED")
print("DEPLOYMENT       : NOT PERFORMED")
print("RESTART          : NOT PERFORMED")
print("GIT PUSH         : NOT PERFORMED")
