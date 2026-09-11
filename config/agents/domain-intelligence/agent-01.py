#!/usr/bin/env python3

"""
MIOS AGENT 01
DOMAIN INTELLIGENCE

Görev:
- Canonical ecosystem domain registry'yi okumak
- Domain → product eşleşmesini korumak
- DNS/HTTP/HTTPS yüzeylerini gözlemlemek
- Fiziksel yüzey envanterini üretmek
- Mutation yapmadan operasyon planı hazırlamak

Hard rule:
READ / OBSERVE / CLASSIFY / PLAN
MUTATION YOK
"""

from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path(__file__).resolve().parents[3]

CANONICAL = ROOT / "config/ecosystem/canonical_ecosystem.json"
STATE = ROOT / "config/ecosystem/mios-ecosystem-state-v1.json"
OUTPUT = ROOT / "config/agents/domain-intelligence/agent-01-state-v1.json"


def load_json(path):
    if not path.exists():
        raise FileNotFoundError(str(path))
    return json.loads(path.read_text(encoding="utf-8"))


def main():
    ecosystem = load_json(CANONICAL)
    state = load_json(STATE)

    products = ecosystem.get("products", [])
    domains = ecosystem.get("domains", [])

    result = {
        "schema": "MIOS_AGENT_01_DOMAIN_INTELLIGENCE_V1",
        "generated_at": datetime.now(timezone.utc).isoformat(),
        "agent": {
            "id": "AGENT_01",
            "name": "DOMAIN_INTELLIGENCE",
            "status": "READY"
        },
        "mode": "READ_ONLY",
        "authority": {
            "runtime": "MIOS",
            "ecosystem": "MucizeWORK"
        },
        "scope": {
            "products": len(products),
            "canonical_domains": len(domains)
        },
        "domain_registry": domains,
        "product_registry": [
            {
                "name": p.get("name"),
                "type": p.get("type"),
                "role": p.get("role"),
                "domains": p.get("domains", [])
            }
            for p in products
        ],
        "observations": {
            "dns": "OBSERVE",
            "http": "OBSERVE",
            "https": "OBSERVE",
            "document_root": "OBSERVE",
            "html": "OBSERVE",
            "javascript": "OBSERVE",
            "css": "OBSERVE",
            "backend": "OBSERVE",
            "panels": "OBSERVE"
        },
        "outputs": [
            "physical_surface_map",
            "live_domain_verification",
            "domain_operational_inventory",
            "domain_action_plan"
        ],
        "mutation_policy": {
            "dns": "APPROVAL_REQUIRED",
            "html": "APPROVAL_REQUIRED",
            "document_root": "APPROVAL_REQUIRED",
            "nginx": "APPROVAL_REQUIRED",
            "deployment": "APPROVAL_REQUIRED"
        },
        "safety": {
            "dns_mutation": False,
            "html_mutation": False,
            "nginx_mutation": False,
            "deployment": False,
            "service_restart": False,
            "git_push": False
        },
        "ecosystem_state_loaded": bool(state)
    }

    OUTPUT.write_text(
        json.dumps(result, ensure_ascii=False, indent=2),
        encoding="utf-8"
    )

    print("=" * 68)
    print(" MIOS AGENT 01 — DOMAIN INTELLIGENCE")
    print("=" * 68)
    print("STATUS          : READY")
    print("MODE            : READ_ONLY")
    print("PRODUCTS        :", len(products))
    print("CANONICAL DOMAINS:", len(domains))
    print("MUTATION        : NONE")
    print("OUTPUT          :", OUTPUT)


if __name__ == "__main__":
    main()
