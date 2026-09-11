from pathlib import Path
import json
from datetime import datetime, timezone

ROOT = Path.cwd()
OUT = ROOT / "config/agents/runtime-observer/runtime-observation-v1.json"

paths = {
    "runtime": ROOT / "runtime",
    "runtime_api": ROOT / "runtime/api",
    "runtime_core": ROOT / "runtime/runtime",
    "solana_adapter": ROOT / "solana-adapter",
    "cfel": ROOT / "cfel",
    "evidence": ROOT / "evidence",
    "artifacts": ROOT / "artifacts",
    "ecosystem": ROOT / "config/ecosystem",
    "agents": ROOT / "config/agents",
}

version_file = ROOT / "runtime/VERSION"
version = version_file.read_text(encoding="utf-8").strip()

observed = {}
for name, path in paths.items():
    observed[name] = {
        "path": str(path),
        "exists": path.exists(),
        "kind": (
            "directory" if path.is_dir()
            else "file" if path.is_file()
            else "missing"
        ),
    }

agent_files = sorted(
    str(p.relative_to(ROOT))
    for p in (ROOT / "config/agents").rglob("*")
    if p.is_file()
)

report = {
    "generated_at": datetime.now(timezone.utc).isoformat(),
    "agent": "MIOS_AGENT_06_RUNTIME_OBSERVER",
    "mode": "READ_ONLY",

    "authority": {
        "ecosystem": "MucizeWORK",
        "core": "MIOS",
    },

    "runtime": {
        "version": version,
        "observed_components": observed,
    },

    "agent_control_plane": {
        "agent_file_count": len(agent_files),
        "files": agent_files,
    },

    "observation": {
        "runtime_present": observed["runtime"]["exists"],
        "api_present": observed["runtime_api"]["exists"],
        "core_present": observed["runtime_core"]["exists"],
        "solana_adapter_present": observed["solana_adapter"]["exists"],
        "cfel_present": observed["cfel"]["exists"],
        "evidence_present": observed["evidence"]["exists"],
        "ecosystem_context_present": observed["ecosystem"]["exists"],
        "agent_control_plane_present": observed["agents"]["exists"],
    },

    "safety": {
        "runtime_modified": False,
        "dns_modified": False,
        "nginx_modified": False,
        "deployment": False,
        "service_restart": False,
        "database_mutation": False,
        "git_push": False,
    },
}

OUT.write_text(
    json.dumps(report, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=" * 68)
print(" MIOS AGENT 06 — RUNTIME OBSERVER")
print("=" * 68)
print("VERSION :", version)
print()

for name, item in observed.items():
    print(
        f'{name:24} '
        f'{item["kind"]:10} '
        f'{"PRESENT" if item["exists"] else "MISSING"}'
    )

print()
print("AGENT FILES :", len(agent_files))
print("OUTPUT      :", OUT)
print()
print("READ-ONLY          : PASS")
print("RUNTIME MUTATION   : NONE")
print("DNS                : NONE")
print("NGINX              : NONE")
print("DEPLOYMENT         : NONE")
print("SERVICE RESTART    : NONE")
print("DATABASE MUTATION  : NONE")
print("GIT PUSH           : NONE")
