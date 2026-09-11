from pathlib import Path
import json
import os
from datetime import datetime, timezone

ROOT = Path.cwd()

result_path = ROOT / (
    "config/ecosystem/action-engine/origin-discovery/"
    "mios-origin-discovery-result-v1.json"
)

result = json.loads(result_path.read_text(encoding="utf-8"))

targets = []

for item in result["results"]:
    targets.append({
        "domain": item["domain"],
        "product": item["product"],
        "classification": item["classification"],
        "dns": item["dns"],
        "tls": item["tls"],
        "http": item["http"],
        "host_origin": {
            "hostinger_local_mapping": "NOT_READ",
            "document_root": "NOT_READ",
            "nginx_vhost": "NOT_READ",
            "apache_vhost": "NOT_READ",
            "litespeed_vhost": "NOT_READ",
            "local_web_root": "NOT_READ"
        },
        "next_operation": (
            "LOCAL_HOST_DISCOVERY_REQUIRED"
            if item["classification"] != "DNS_MISSING"
            else "DNS_CONFIGURATION_REVIEW_REQUIRED"
        ),
        "mutation_allowed": False
    })

payload = {
    "schema": "MIOS_HOST_ORIGIN_MAP_V1",
    "generated_at": datetime.now(timezone.utc).isoformat(),

    "authority": {
        "operating_system": "MIOS",
        "ecosystem": "MucizeWORK"
    },

    "purpose": (
        "Map publicly verified domains to their local Hostinger "
        "origin, document root and web-server configuration without mutation."
    ),

    "execution": {
        "mode": "READ_ONLY",
        "host_access": True,
        "filesystem_inspection": "ALLOWED",
        "configuration_mutation": False
    },

    "targets": targets,

    "local_discovery_targets": [
        "/home/*/domains/*/public_html",
        "/home/*/public_html",
        "/var/www",
        "/etc/nginx",
        "/etc/apache2",
        "/etc/httpd",
        "/usr/local/lsws/conf",
        "/usr/local/lsws/conf/vhosts"
    ],

    "safety": {
        "dns_mutation": False,
        "html_mutation": False,
        "nginx_mutation": False,
        "apache_mutation": False,
        "litespeed_mutation": False,
        "deployment": False,
        "service_restart": False,
        "git_push": False
    }
}

out = ROOT / (
    "config/ecosystem/action-engine/origin-discovery/"
    "mios-host-origin-map-v1.json"
)

out.write_text(
    json.dumps(payload, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=" * 70)
print(" MIOS — HOST ORIGIN MAP")
print("=" * 70)
print("TARGETS           :", len(targets))
print("MODE              : READ_ONLY")
print("HOST DISCOVERY    : READY")
print("DOCUMENT ROOT     : NOT READ")
print("NGINX             : NOT READ")
print("LITESPEED         : NOT READ")
print("MUTATION          : NONE")
print("OUTPUT            :", out)
