from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()

COMM = ROOT / "config/agents/commercial/commercial-operating-model-v1.json"
SURFACE = ROOT / "config/agents/surface-provisioning/surface-provisioning-plan-v1.json"
OUT = ROOT / "config/agents/customer-provisioning/customer-provisioning-model-v1.json"

commercial = json.loads(COMM.read_text(encoding="utf-8"))
surface = json.loads(SURFACE.read_text(encoding="utf-8"))

products = commercial["products"]
domains = commercial["domain_commercial_map"]

product_plans = []

for name, definition in products.items():
    product_plans.append({
        "product": name,
        "commercial_model": definition["model"],
        "billing_model": definition["billing"],
        "entitlement": definition["entitlement"],

        "customer_lifecycle": [
            "DISCOVERY",
            "REGISTRATION",
            "AUTHENTICATION",
            "WORKSPACE_CREATION",
            "PLAN_SELECTION",
            "PAYMENT",
            "ENTITLEMENT",
            "PROVISIONING",
            "ACTIVE",
            "USAGE",
            "RENEWAL",
            "CANCELLATION"
        ],

        "workspace": {
            "tenant_id": "GENERATED_ON_PROVISIONING",
            "rbac": "ROLE_AND_SCOPE",
            "product_access": "ENTITLEMENT_CONTROLLED"
        },

        "provisioning": {
            "passport": "GENERATE_OR_REUSE",
            "entitlement": "ISSUE_AFTER_PAYMENT",
            "workspace": "CREATE_AFTER_ENTITLEMENT",
            "api_access": "ISSUE_IF_PLAN_ALLOWS",
            "domain_binding": "BIND_TO_PRODUCT",
            "audit": "CFEL_EVIDENCE"
        }
    })

domain_bindings = []

for d in domains:
    domain_bindings.append({
        "domain": d["domain"],
        "product": d["product"],
        "customer_entry": "PRODUCT_LANDING_SURFACE",
        "authentication": "MIOS_IDENTITY",
        "workspace": "CUSTOMER_WORKSPACE",
        "entitlement": d["entitlement"],
        "billing": d["billing_model"],
        "provisioning": "MIOS_PROVISIONING",
        "usage": "MIOS_USAGE_METERING",
        "audit": "CFEL",
        "state": "READY_FOR_IMPLEMENTATION"
    })

state_machine = {
    "DISCOVER": "Customer reaches a product/domain surface",
    "REGISTER": "Customer creates or claims an MIOS identity",
    "AUTHENTICATE": "Identity is verified",
    "WORKSPACE": "Tenant workspace is created",
    "PLAN": "Commercial plan is selected",
    "PAYMENT": "Payment provider confirms payment",
    "ENTITLEMENT": "MIOS grants the purchased capability",
    "PROVISION": "Product/API/workspace access is provisioned",
    "ACTIVE": "Customer can use the purchased product",
    "METER": "Usage is measured against entitlement",
    "BILL": "Recurring or transactional charges are recorded",
    "RENEW": "Subscription renews or enters churn flow",
    "CANCEL": "Entitlement is revoked according to policy"
}

report = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "agent": "MIOS_AGENT_04_CUSTOMER_PROVISIONING",
    "mode": "READ_ONLY_CUSTOMER_OPERATING_MODEL",

    "authority": {
        "ecosystem": "MucizeWORK",
        "core": "MIOS"
    },

    "objective": (
        "Define the customer lifecycle from domain entry through "
        "identity, workspace, payment, entitlement, provisioning, "
        "usage and renewal."
    ),

    "product_count": len(product_plans),
    "domain_count": len(domain_bindings),

    "products": product_plans,
    "domain_bindings": domain_bindings,
    "state_machine": state_machine,

    "customer_control_plane": {
        "entry": "PRODUCT_DOMAIN",
        "identity": "MIOS_IDENTITY",
        "workspace": "TENANT_WORKSPACE",
        "products": "ENTITLEMENT_CATALOG",
        "agents": "PLAN_CONTROLLED",
        "automation": "ENTITLEMENT_CONTROLLED",
        "api_keys": "PLAN_CONTROLLED",
        "usage": "METERED",
        "billing": "SUBSCRIPTION_OR_TRANSACTION",
        "audit": "CFEL"
    },

    "implementation_dependencies": {
        "payment_provider": "PENDING",
        "self_service_registration": "PENDING",
        "customer_workspace": "PENDING",
        "usage_metering": "PENDING",
        "automated_provisioning": "PENDING",
        "billing_ui": "PENDING"
    },

    "safety": {
        "customer_data_created": False,
        "payments_enabled": False,
        "subscriptions_mutated": False,
        "entitlements_mutated": False,
        "api_keys_created": False,
        "domains_mutated": False,
        "dns_modified": False,
        "nginx_modified": False,
        "deployment": False,
        "service_restart": False,
        "git_push": False
    }
}

OUT.write_text(
    json.dumps(report, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=" * 70)
print(" MIOS AGENT 04 — CUSTOMER / WORKSPACE / PROVISIONING")
print("=" * 70)
print()
print("PRODUCTS :", len(product_plans))
print("DOMAINS  :", len(domain_bindings))
print()
print("CUSTOMER FLOW")
print("DOMAIN → IDENTITY → WORKSPACE → PLAN → PAYMENT")
print("       → ENTITLEMENT → PROVISIONING → ACTIVE")
print("       → USAGE → BILLING → RENEWAL / CANCEL")
print()

for p in product_plans:
    print(
        f'{p["product"]:20} | '
        f'{p["commercial_model"]:24} | '
        f'{p["entitlement"]}'
    )

print()
print("OUTPUT:", OUT)
print()
print("CUSTOMER DATA     : NOT CREATED")
print("PAYMENTS          : NOT ENABLED")
print("ENTITLEMENTS      : NOT MUTATED")
print("API KEYS          : NOT CREATED")
print("DNS               : NOT MODIFIED")
print("NGINX             : NOT MODIFIED")
print("DEPLOYMENT        : NOT PERFORMED")
print("RESTART           : NOT PERFORMED")
print("GIT PUSH          : NOT PERFORMED")
