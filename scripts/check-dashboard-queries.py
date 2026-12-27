"""Check dashboard queries on a local Prometheus endpoint without creating visits."""

import argparse
import json
import math
from http.client import HTTPConnection
from pathlib import Path
from urllib.parse import urlencode


def check(port):
    results = {}
    errors = 0
    for path in sorted(Path("monitoring/grafana/dashboards").glob("*.json")):
        dashboard = json.loads(path.read_text(encoding="utf-8"))
        for panel in dashboard["panels"]:
            for target in panel["targets"]:
                if target["datasource"]["uid"] != "Prometheus":
                    continue
                query = target["expr"].replace("$__rate_interval", "5m")
                if query not in results:
                    conn = HTTPConnection("127.0.0.1", port, timeout=8)
                    try:
                        conn.request("GET", "/api/v1/query?" + urlencode({"query": query}))
                        with conn.getresponse() as response:
                            data = json.load(response)
                    finally:
                        conn.close()
                    if data.get("status") != "success":
                        results[query] = "ERROR " + data.get("error", "query failed")
                        errors += 1
                    else:
                        rows = data["data"]["result"]
                        valid = sum(math.isfinite(float(row["value"][1])) for row in rows)
                        results[query] = f"{valid}/{len(rows)}" if rows else "EMPTY"
                print(path.stem, panel["title"], target["refId"], results[query])
    if not results or errors:
        raise SystemExit("Check Prometheus queries and the working directory")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--port", type=int, default=19090)
    check(parser.parse_args().port)
