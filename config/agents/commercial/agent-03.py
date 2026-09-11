from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()

STATE = ROOT / "config/ecosystem/mios-ecosystem-state-v1.json"
INV = ROOT / "config/agents/domain-intelligence/domain-operational-inventory-v1.json"
OUT = ROOT / "config/agents/commercial/commercial-operating-model-v1.json"

state = json.loads(STATE.read_text(encoding="utf-8"))
inventory = json.loads(INV.read_text(encoding="utf-8"))

products = {}
for d in inventory["domains"]:
    products.setdefault(d["product"], []).append(d["domain"])

catalog = {
    "MIOS": {
        "model": "B2B_SAAS",
        "billing": "SUBSCRIPTION",
        "entitlement": "MIOS_CORE",
        "usage_metering": True
    },
    "MigeOS": {
        "model": "EDUCATION_SAAS",
        "billing": "SUBSCRIPTION_OR_LICENSE",
        "entitlement": "MIGEOS",
        "usage_metering": True
    },
    "MucizeGPT": {
        "model": "AI_SAAS",
        "billing": "SUBSCRIPTION",
        "entitlement": "MUCIZEGPT",
        "usage_metering": True
    },
    "SpeakAndGo": {
        "model": "MEDIA_EDUCATION",
        "billing": "SUBSCRIPTION_OR_TRANSACTION",
        "entitlement": "SPEAKANDGO",
        "usage_metering": True
    },
    "MucizeXIS": {
        "model": "COMMERCE",
        "billing": "TRANSACTION",
        "entitlement": "MUCIZEXIS",
        "usage_metering": True
    },
    "Dijital Parsel": {
        "model": "WEB3_PROPERTY",
        "billing": "TRANSACTION",
        "entitlement": "DIJITAL_PARSEL",
        "usage_metering": True
    },
    "DriverLoad": {
        "model": "LOGISTICS",
        "billing": "TRANSACTION_OR_COMMISSION",
        "entitlement": "DRIVERLOAD",
        "usage_metering": True
    }
}

domain_commercial = []

for product, domains in products.items():
    definition = catalog.get(
        product,
        {
            "model": "UNCLASSIFIED",
            "billing": "PENDING",
            "entitlement": product.upper().replace(" ", "_"),
            "usage_metering": False
        }
    )

    for domain in domains:
        domain_commercial.append({
            "domain": domain,
            "product": product,
            "commercial_model": definition["model"],
            "billing_model": definition["billing"],
            "entitlement": definition["entitlement"],
            "usage_metering": definition["usage_metering"],
            "customer_access": "PENDING",
            "payment_provider": "PENDING",
            "subscription_state": "PENDING",
            "provisioning_state": "PENDING"
        })

commercial_flow = [
    "DOMAIN",
    "PRODUCT",
    "CUSTOMER",
    "AUTHENTICATION",
    "ENTITLEMENT",
    "PLAN",
    "PAYMENT",
    "PROVISIONING",
    "USAGE_METERING",
    "MRR",
    "ARR",
    "RENEWAL_OR_CHURN"
]

report = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "agent": "MIOS_AGENT_03_COMMERCIAL",
    "mode": "READ_ONLY_COMMERCIAL_SYNTHESIS",

    "authority": {
        "ecosystem": "MucizeWORK",
        "core": "MIOS"
    },

    "product_count": len(catalog),
    "domain_count": len(domain_commercial),

    "products": catalog,

    "domain_commercial_map": domain_commercial,

    "operating_flow": commercial_flow,

    "revenue_model": {
        "MRR": "subscription_revenue + usage_revenue + recurring_contract_revenue",
        "ARR": "MRR * 12",
        "Net_New_MRR": "New_MRR + Expansion_MRR - Churned_MRR",
        "transaction_revenue": [
            "commerce",
            "web3",
            "logistics",
            "marketplace"
        ]
    },

    "required_runtime_components": {
        "authentication": "EXISTING_OR_PARTIAL",
        "entitlement": "EXISTING",
        "subscription_state": "EXISTING_OR_PARTIAL",
        "payment_provider": "PENDING",
        "usage_metering": "PENDING",
        "customer_workspace": "PENDING",
        "provisioning": "PENDING",
        "billing_ui": "PENDING"
    },

    "safety": {
        "payments_enabled": False,
        "billing_mutated": False,
        "subscriptions_mutated": False,
        "customer_data_mutated": False,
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
print(" MIOS AGENT 03 — COMMERCIAL / ENTITLEMENT")
print("=" * 70)
print()
print("PRODUCTS :", len(catalog))
print("DOMAINS  :", len(domain_commercial))
print()
print("DOMAIN → PRODUCT → BILLING → ENTITLEMENT")

for x in domain_commercial:
    print(
        f'{x["domain"]:38} | '
        f'{x["product"]:15} | '
        f'{x["billing_model"]:28} | '
        f'{x["entitlement"]}'
    )

print()
print("OUTPUT:", OUT)
print()
print("PAYMENT PROVIDER : PENDING")
print("USAGE METERING   : PENDING")
print("CUSTOMER WORKSPACE: PENDING")
print("PROVISIONING     : PENDING")
print("BILLING UI       : PENDING")
print()
print("NO COMMERCIAL MUTATION")
