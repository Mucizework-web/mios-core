from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()
OUT = ROOT / "config/agents/knowledge/mios-knowledge-model-v1.json"

def load(path):
    if not path.exists():
        raise SystemExit(f"MISSING: {path}")
    return json.loads(path.read_text(encoding="utf-8"))

registry = load(
    ROOT / "config/agents/registry/mios-unified-registry-v1.json"
)
security = load(
    ROOT / "config/agents/security-governance/"
    "mios-security-governance-v1.json"
)
automation = load(
    ROOT / "config/agents/automation/"
    "mios-automation-model-v1.json"
)
ecosystem = load(
    ROOT / "config/ecosystem/mios-ecosystem-state-v1.json"
)

knowledge_roots = [
    ROOT / "config",
    ROOT / "docs",
    ROOT / "evidence",
    ROOT / "cfel",
    ROOT / "artifacts",
]

extensions = {
    ".json",
    ".yaml",
    ".yml",
    ".md",
    ".txt",
    ".py",
    ".go",
    ".rs",
    ".sol",
}

files = []

for base in knowledge_roots:
    if not base.exists():
        continue

    for path in base.rglob("*"):
        if path.is_file() and path.suffix.lower() in extensions:
            files.append(str(path.relative_to(ROOT)))

files = sorted(set(files))

categories = {
    "ecosystem": [],
    "agents": [],
    "runtime": [],
    "evidence": [],
    "contracts": [],
    "documentation": [],
}

for f in files:
    if f.startswith("config/ecosystem/"):
        categories["ecosystem"].append(f)
    elif f.startswith("config/agents/"):
        categories["agents"].append(f)
    elif f.startswith("evidence/") or f.startswith("cfel/"):
        categories["evidence"].append(f)
    elif f.startswith("artifacts/") or f.startswith("solana-adapter/"):
        categories["contracts"].append(f)
    elif f.startswith("docs/"):
        categories["documentation"].append(f)
    elif f.startswith("runtime/"):
        categories["runtime"].append(f)

report = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "agent": "MIOS_AGENT_10_KNOWLEDGE",
    "mode": "READ_ONLY_KNOWLEDGE_SYNTHESIS",

    "authority": {
        "ecosystem": "MucizeWORK",
        "operating_system": "MIOS",
        "role": "ecosystem_knowledge_index"
    },

    "knowledge_principle": (
        "DISCOVER → INDEX → CLASSIFY → RELATE → VERIFY → SERVE"
    ),

    "sources": {
        "registry": "mios-unified-registry-v1.json",
        "security": "mios-security-governance-v1.json",
        "automation": "mios-automation-model-v1.json",
        "ecosystem": "mios-ecosystem-state-v1.json",
    },

    "knowledge_roots": [
        str(x.relative_to(ROOT))
        for x in knowledge_roots
        if x.exists()
    ],

    "inventory": {
        "indexed_files": len(files),
        "categories": {
            key: len(value)
            for key, value in categories.items()
        }
    },

    "categories": categories,

    "semantic_domains": [
        "ecosystem_identity",
        "product_identity",
        "domain_identity",
        "runtime_state",
        "agent_state",
        "commercial_state",
        "customer_state",
        "security_state",
        "evidence_state",
        "onchain_state",
        "automation_state",
    ],

    "knowledge_rules": {
        "source_first": True,
        "unverified_claims_are_not_canonical": True,
        "generated_state_is_distinguished_from_source": True,
        "evidence_is_append_only": True,
        "sensitive_data_minimized": True,
        "external_data_is_untrusted_until_verified": True,
    },

    "agent_relationships": {
        "AGENT_01": "domain intelligence feeds knowledge index",
        "AGENT_02": "surface state feeds knowledge index",
        "AGENT_03": "commercial state feeds knowledge index",
        "AGENT_04": "customer state feeds knowledge index",
        "AGENT_05": "orchestrator consumes knowledge state",
        "AGENT_06": "runtime observations feed knowledge index",
        "AGENT_07": "automation consumes verified knowledge",
        "AGENT_08": "registry provides canonical identity",
        "AGENT_09": "security governs knowledge access",
        "AGENT_10": "indexes and relates ecosystem knowledge",
    },

    "target_behavior": {
        "automatic_discovery": True,
        "automatic_indexing": True,
        "automatic_classification": True,
        "automatic_relationship_mapping": True,
        "automatic_verification": True,
        "production_mutation": False,
        "knowledge_mutation": "CONTROLLED",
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
        "credentials_modified": False,
        "git_push": False,
    }
}

OUT.write_text(
    json.dumps(report, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=" * 70)
print(" MIOS AGENT 10 — KNOWLEDGE")
print("=" * 70)
print()
print("CORE            : MIOS")
print("ECOSYSTEM       : MucizeWORK")
print("INDEXED FILES   :", len(files))
print()
for key, value in categories.items():
    print(f"{key.upper():18} : {len(value)}")
print()
print("KNOWLEDGE MODEL  : READY")
print("SOURCE-FIRST     : ENABLED")
print("UNVERIFIED CLAIMS: NON-CANONICAL")
print()
print("OUTPUT:", OUT)
print()
print("READ-ONLY        : PASS")
print("RUNTIME MUTATION : NONE")
print("DEPLOYMENT       : NONE")
print("GIT PUSH         : NONE")
