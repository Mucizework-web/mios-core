#!/usr/bin/env python3

from pathlib import Path
import json
import re

ROOT = Path.cwd()

SEARCH_DIRS = [
    ROOT,
    ROOT / "01_MIOS_CORE",
    ROOT / "02_MUCIZE_SUITES",
]

IGNORE = {
    ".git",
    "node_modules",
    "dist",
    "build",
    ".next",
    "__pycache__",
    ".venv",
    "venv"
}

EXTENSIONS = {
    ".ts",
    ".tsx",
    ".js",
    ".jsx",
    ".py",
    ".json",
    ".html"
}

PATTERNS = {
    "LOGIN": re.compile(r"(api/auth/login|login|sign.?in)", re.I),
    "REGISTER": re.compile(r"(api/auth/register|register|sign.?up)", re.I),
    "LOGOUT": re.compile(r"(api/auth/logout|logout|sign.?out)", re.I),
    "SESSION": re.compile(r"(session|cookie|jwt|bearer|access.?token|refresh.?token)", re.I),
    "ROLE": re.compile(r"(role|student|teacher|school.?admin)", re.I),
    "PASSWORD": re.compile(r"(password|bcrypt|argon2|scrypt|hash)", re.I),
    "DATABASE": re.compile(r"(postgres|postgresql|mysql|sqlite|prisma|drizzle|typeorm|sequelize)", re.I)
}

results = {
    "identity": {
        "operating_system": "MIOS",
        "education_os": "MigeOS",
        "platform": "MIOS EDU"
    },
    "mode": "READ_ONLY_DISCOVERY",
    "files_scanned": 0,
    "matches": {},
    "auth_surface": {
        "login": [],
        "register": [],
        "logout": [],
        "session": [],
        "role": [],
        "password": [],
        "database": []
    },
    "safety": {
        "runtime_mutation": False,
        "database_mutation": False,
        "dns_mutation": False,
        "nginx_mutation": False,
        "deployment": False,
        "service_restart": False,
        "git_push": False
    }
}

seen = set()

for base in SEARCH_DIRS:
    if not base.exists():
        continue

    for path in base.rglob("*"):
        if not path.is_file():
            continue

        if any(part in IGNORE for part in path.parts):
            continue

        if path.suffix.lower() not in EXTENSIONS:
            continue

        try:
            resolved = path.resolve()
        except Exception:
            continue

        if resolved in seen:
            continue

        seen.add(resolved)
        results["files_scanned"] += 1

        try:
            text = path.read_text(encoding="utf-8", errors="ignore")
        except Exception:
            continue

        relative = str(path.relative_to(ROOT))

        file_matches = []

        for category, pattern in PATTERNS.items():
            if pattern.search(text):
                file_matches.append(category)

                key = category.lower()

                if len(results["auth_surface"][key]) < 100:
                    results["auth_surface"][key].append(relative)

        if file_matches:
            results["matches"][relative] = file_matches

output = ROOT / \
    "config/migeos/auth/discovery/" \
    "migeos-auth-surface-discovery-v1.json"

output.write_text(
    json.dumps(results, indent=2, ensure_ascii=False),
    encoding="utf-8"
)

print("======================================================================")
print(" MIOS — MIGEOS AUTH SURFACE DISCOVERY")
print("======================================================================")
print(f"FILES SCANNED        : {results['files_scanned']}")

for key, value in results["auth_surface"].items():
    print(f"{key.upper():20} : {len(value)}")

print("")
print("MODE                 : READ_ONLY_DISCOVERY")
print("RUNTIME MUTATION     : NONE")
print("DATABASE MUTATION    : NONE")
print("DNS MUTATION         : NONE")
print("NGINX MUTATION       : NONE")
print("DEPLOYMENT           : NONE")
print("SERVICE RESTART      : NONE")
print("GIT PUSH             : NONE")
print("")
print("OUTPUT:")
print(output)
