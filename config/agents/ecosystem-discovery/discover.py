#!/usr/bin/env python3
import json
import re
from pathlib import Path
from datetime import datetime, timezone

ROOT = Path("/home/yunuskalkan")
OUT = Path("/home/yunuskalkan/01_MIOS_CORE/MIOS_ROOT/config/agents/ecosystem-discovery/output")
OUT.mkdir(parents=True, exist_ok=True)

EXCLUDED = {
    ".git", ".cache", ".npm", ".cargo", ".rustup",
    "node_modules", "__pycache__", ".ssh"
}

DOMAIN_RE = re.compile(
    r'(?<![A-Za-z0-9-])'
    r'(?:[a-zA-Z0-9ğüşöçıİĞÜŞÖÇ-]+\.)+'
    r'(?:com|net|org|info|biz|site|online|xyz|shop|tv|email|company|fun|tr|com\.tr|şirketi|çevrimiçi)'
    r'(?![A-Za-z0-9-])',
    re.IGNORECASE
)

CLASS_DIRS = {
    "01_MIOS_CORE": "CORE",
    "02_MUCIZE_SUITES": "PRODUCT",
    "03_TRADING_BOTS": "ORCHESTRATOR",
    "04_RELEASES_ARCHIVE": "ARCHIVE",
    "05_SCRIPTS": "APPLICATION"
}

def allowed(p):
    return not any(part in EXCLUDED for part in p.parts)

def classify(p):
    for part, kind in CLASS_DIRS.items():
        if part in p.parts:
            return kind

    n = p.name.lower()

    if n.endswith((".html", ".htm")):
        return "WEB"
    if "panel" in n or "console" in n or "dashboard" in n:
        return "PANEL"
    if "api" in n:
        return "API"
    if "service" in n or "daemon" in n:
        return "SERVICE"
    if n.endswith((".py", ".go", ".js", ".ts")):
        return "APPLICATION"
    if "evidence" in p.parts or "cfel" in p.parts:
        return "EVIDENCE"

    return "UNKNOWN"

files = []
domains = set()
applications = []
services = []
panels = []

for p in ROOT.rglob("*"):
    if not allowed(p):
        continue

    try:
        if p.is_file():
            item = {
                "path": str(p),
                "name": p.name,
                "extension": p.suffix.lower(),
                "size": p.stat().st_size,
                "classification": classify(p)
            }
            files.append(item)

            if item["classification"] == "PANEL":
                panels.append(item)
            elif item["classification"] == "SERVICE":
                services.append(item)
            elif item["classification"] == "APPLICATION":
                applications.append(item)

            if p.suffix.lower() in {
                ".html", ".htm", ".py", ".js", ".ts",
                ".json", ".yaml", ".yml", ".md", ".txt"
            }:
                try:
                    if p.stat().st_size <= 5_000_000:
                        text = p.read_text(
                            encoding="utf-8",
                            errors="ignore"
                        )
                        domains.update(DOMAIN_RE.findall(text))
                except Exception:
                    pass
    except (PermissionError, OSError):
        continue

inventory = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "agent": "ecosystem-discovery",
    "mode": "READ_ONLY",
    "root": str(ROOT),
    "counts": {
        "files": len(files),
        "applications": len(applications),
        "services": len(services),
        "panels": len(panels),
        "domains": len(domains)
    },
    "files": files
}

domain_data = {
    "generated_at": inventory["generated_at"],
    "mode": "READ_ONLY",
    "domains": sorted(domains)
}

application_data = {
    "generated_at": inventory["generated_at"],
    "mode": "READ_ONLY",
    "applications": applications
}

service_data = {
    "generated_at": inventory["generated_at"],
    "mode": "READ_ONLY",
    "services": services
}

summary = {
    "generated_at": inventory["generated_at"],
    "agent": "ecosystem-discovery",
    "root": str(ROOT),
    "files": len(files),
    "applications": len(applications),
    "services": len(services),
    "panels": len(panels),
    "domains": len(domains),
    "status": "DISCOVERY_COMPLETE"
}

(OUT / "ecosystem-inventory.json").write_text(
    json.dumps(inventory, ensure_ascii=False, indent=2),
    encoding="utf-8"
)
(OUT / "domain-discovery.json").write_text(
    json.dumps(domain_data, ensure_ascii=False, indent=2),
    encoding="utf-8"
)
(OUT / "application-discovery.json").write_text(
    json.dumps(application_data, ensure_ascii=False, indent=2),
    encoding="utf-8"
)
(OUT / "service-discovery.json").write_text(
    json.dumps(service_data, ensure_ascii=False, indent=2),
    encoding="utf-8"
)
(OUT / "discovery-summary.json").write_text(
    json.dumps(summary, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=== ECOSYSTEM DISCOVERY ===")
print("ROOT         :", ROOT)
print("FILES        :", len(files))
print("APPLICATIONS :", len(applications))
print("SERVICES     :", len(services))
print("PANELS       :", len(panels))
print("DOMAINS      :", len(domains))
print("STATUS       : DISCOVERY_COMPLETE")
print("MODE         : READ_ONLY")
print("OUTPUT       :", OUT)
