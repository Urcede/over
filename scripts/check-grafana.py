"""Verify file provisioning in the disposable CI stack. The workflow retries startup."""

import base64
import json
import os
import sys
from http.client import HTTPConnection, HTTPException
from pathlib import Path
from urllib.parse import quote


def check(directory):
    dashboards = {}
    for path in sorted(directory.glob("*.json")):
        uid = json.loads(path.read_text(encoding="utf-8")).get("uid")
        if not isinstance(uid, str) or not uid.strip() or uid in dashboards:
            raise ValueError(f"{path}: missing, invalid or duplicate dashboard UID {uid!r}")
        dashboards[uid] = path
    if not dashboards:
        raise ValueError(f"No dashboards in {directory}")

    credentials = f"{os.environ['GRAFANA_ADMIN_USER']}:{os.environ['GRAFANA_ADMIN_PASSWORD']}"
    token = base64.b64encode(credentials.encode()).decode()
    for uid, path in dashboards.items():
        url = "/api/dashboards/uid/" + quote(uid, safe="")
        connection = HTTPConnection("127.0.0.1", 3000, timeout=5)
        try:
            connection.request("GET", url, headers={"Authorization": f"Basic {token}"})
            with connection.getresponse() as response:
                if response.status != 200:
                    raise ValueError(f"HTTP {response.status}")
                data = json.load(response)
            if data["meta"]["provisioned"] is not True or data["dashboard"]["uid"] != uid:
                raise ValueError("expected a provisioned dashboard with matching UID")
        except (OSError, HTTPException, ValueError, KeyError, TypeError) as error:
            raise ValueError(f"{path} ({uid}): {error}") from error
        finally:
            connection.close()
    print(f"Grafana provisioned {len(dashboards)} dashboards: {', '.join(dashboards)}")


if __name__ == "__main__":
    try:
        check(Path("monitoring/grafana/dashboards"))
    except ValueError as error:
        sys.exit(str(error))
