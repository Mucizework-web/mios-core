from pathlib import Path
import json
import socket
import ssl
import urllib.request
import urllib.error
from datetime import datetime, timezone

ROOT = Path.cwd()

PLAN = ROOT / (
    "config/ecosystem/action-engine/origin-discovery/"
    "mios-origin-discovery-plan-v1.json"
)

plan = json.loads(PLAN.read_text(encoding="utf-8"))

results = []

def dns_probe(domain):
    try:
        infos = socket.getaddrinfo(domain, 443, type=socket.SOCK_STREAM)
        addresses = sorted(set(x[4][0] for x in infos))
        return {
            "resolved": True,
            "addresses": addresses
        }
    except Exception as e:
        return {
            "resolved": False,
            "addresses": [],
            "error": type(e).__name__
        }

def tls_probe(domain):
    try:
        ctx = ssl.create_default_context()
        with socket.create_connection((domain, 443), timeout=8) as raw:
            with ctx.wrap_socket(raw, server_hostname=domain) as tls:
                cert = tls.getpeercert()
                return {
                    "reachable": True,
                    "tls_version": tls.version(),
                    "cipher": tls.cipher()[0] if tls.cipher() else None,
                    "certificate_subject": str(
                        cert.get("subject", "")
                    )[:500]
                }
    except Exception as e:
        return {
            "reachable": False,
            "error": type(e).__name__
        }

def http_probe(domain):
    url = f"https://{domain}/"

    req = urllib.request.Request(
        url,
        headers={
            "User-Agent": "MIOS-Origin-Discovery/1.0"
        }
    )

    try:
        with urllib.request.urlopen(req, timeout=12) as r:
            body = r.read(16384)

            return {
                "reachable": True,
                "status": r.status,
                "final_url": r.geturl(),
                "content_type": r.headers.get("content-type"),
                "server": r.headers.get("server"),
                "content_length": len(body),
                "html_detected": (
                    b"<html" in body.lower()
                    or b"<!doctype html" in body.lower()
                )
            }

    except urllib.error.HTTPError as e:
        return {
            "reachable": True,
            "status": e.code,
            "final_url": url,
            "error": "HTTP_ERROR"
        }

    except Exception as e:
        return {
            "reachable": False,
            "error": type(e).__name__
        }

for item in plan["plans"]:
    domain = item["domain"]

    dns = dns_probe(domain)

    if dns["resolved"]:
        tls = tls_probe(domain)
        http = http_probe(domain)
    else:
        tls = {
            "reachable": False,
            "skipped": True
        }
        http = {
            "reachable": False,
            "skipped": True
        }

    if not dns["resolved"]:
        state = "DNS_MISSING"
    elif http.get("status") == 200:
        state = "HTTP_200"
    elif http.get("status") == 404:
        state = "HTTP_404"
    elif tls.get("reachable") and not http.get("reachable"):
        state = "TLS_REACHABLE_HTTP_UNVERIFIED"
    else:
        state = "ORIGIN_UNVERIFIED"

    results.append({
        "domain": domain,
        "product": item["product"],
        "previous_state": item["current_state"],
        "classification": state,
        "dns": dns,
        "tls": tls,
        "http": http,

        "origin": {
            "identified": False,
            "document_root_identified": False,
            "method": "NOT_INFERRED_FROM_PUBLIC_PROBE"
        },

        "mutation": {
            "allowed": False,
            "performed": False
        }
    })

summary = {}

for x in results:
    s = x["classification"]
    summary[s] = summary.get(s, 0) + 1

output = {
    "schema": "MIOS_ORIGIN_DISCOVERY_RESULT_V1",
    "generated_at": datetime.now(timezone.utc).isoformat(),

    "authority": {
        "operating_system": "MIOS",
        "ecosystem": "MucizeWORK"
    },

    "mode": "READ_ONLY",

    "summary": {
        "domains": len(results),
        "classifications": summary
    },

    "results": results,

    "important_boundary": {
        "public_probe_does_not_identify_hostinger_document_root": True,
        "document_root_requires_host_access_or_known_mapping": True,
        "dns_changes_not_performed": True,
        "nginx_changes_not_performed": True,
        "html_changes_not_performed": True,
        "deployment_not_performed": True
    },

    "safety": {
        "dns_mutation": False,
        "html_mutation": False,
        "nginx_mutation": False,
        "deployment": False,
        "service_restart": False,
        "database_mutation": False,
        "git_push": False
    }
}

OUT = ROOT / (
    "config/ecosystem/action-engine/origin-discovery/"
    "mios-origin-discovery-result-v1.json"
)

OUT.write_text(
    json.dumps(output, ensure_ascii=False, indent=2),
    encoding="utf-8"
)

print("=" * 70)
print(" MIOS — LIVE ORIGIN DISCOVERY")
print("=" * 70)
print("DOMAINS SCANNED :", len(results))

for key, value in sorted(summary.items()):
    print(f"{key:<32}: {value}")

print()
print("MODE            : READ_ONLY")
print("DNS MUTATION    : NONE")
print("NGINX MUTATION  : NONE")
print("HTML MUTATION   : NONE")
print("DEPLOYMENT      : NONE")
print("GIT PUSH        : NONE")
print()
print("OUTPUT          :", OUT)
