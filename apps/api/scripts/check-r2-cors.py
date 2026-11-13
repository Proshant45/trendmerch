#!/usr/bin/env python3
"""Check live upload preflights for every origin in deploy/r2-cors.json."""
import argparse
import json
from pathlib import Path
import sys
import urllib.error
import urllib.parse
import urllib.request

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--endpoint", required=True, help="R2 S3 HTTPS endpoint, without credentials or query")
parser.add_argument("--bucket", default="trendmerch")
args = parser.parse_args()
endpoint = urllib.parse.urlsplit(args.endpoint)
if endpoint.scheme != "https" or not endpoint.hostname or endpoint.username or endpoint.password or endpoint.query or endpoint.fragment or endpoint.path not in ("", "/"):
    parser.error("Use an HTTPS endpoint origin without credentials, path, query or fragment")
policy = json.loads((Path(__file__).resolve().parents[1] / "deploy/r2-cors.json").read_text())
origins = list(dict.fromkeys(origin for rule in policy for origin in rule["AllowedOrigins"]))
target = args.endpoint.rstrip("/") + "/" + urllib.parse.quote(args.bucket, safe="") + "/deployment-checks/cors-preflight.png"
failed = False
for origin in origins:
    request = urllib.request.Request(target, method="OPTIONS", headers={
        "Origin": origin,
        "Access-Control-Request-Method": "PUT",
        "Access-Control-Request-Headers": "content-type",
    })
    try:
        try:
            response = urllib.request.urlopen(request, timeout=20)
        except urllib.error.HTTPError as error:
            response = error
        with response:
            methods = {item.strip().upper() for item in response.headers.get("Access-Control-Allow-Methods", "").split(",")}
            headers = {item.strip().lower() for item in response.headers.get("Access-Control-Allow-Headers", "").split(",")}
            passed = (
                200 <= response.status < 300
                and response.headers.get("Access-Control-Allow-Origin") == origin
                and "PUT" in methods
                and bool(headers & {"content-type", "*"})
            )
            print(f"{'PASS' if passed else 'FAIL'} {origin}: HTTP {response.status}; exact origin, PUT and Content-Type allowed={passed}")
            failed |= not passed
    except (urllib.error.URLError, TimeoutError):
        print(f"FAIL {origin}: network request failed")
        failed = True
sys.exit(1 if failed else 0)
