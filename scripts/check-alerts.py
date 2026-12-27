"""Verify server101 Prometheus rules and Alertmanager discovery without sending alerts."""

import argparse
import json
from urllib.parse import urlsplit
from urllib.request import urlopen


EXPECTED = {
    "go-mon-availability": {"GoBackendUnavailable", "HostRootDiskLow"},
    "infrastructure-alerts": {
        "HighCPUUsage", "CriticalCPUUsage", "HighMemoryUsage", "CriticalMemoryUsage",
        "CriticalDiskSpace", "RedisUnavailable", "NodeExporterDown", "CadvisorDown",
        "HighHTTPErrorRate",
    },
    "docker-container-alerts": {
        "alloy", "backend-go", "caddy", "grafana", "loki", "node-exporter",
        "postgres", "redis", "redis-exporter",
    },
}


def verify(groups, receivers):
    observed = {name: set() for name in EXPECTED}
    for group in groups:
        name = group["name"]
        if name not in observed:
            continue
        for rule in group["rules"]:
            if rule["health"] != "ok":
                raise SystemExit(f"{rule['name']} evaluation: {rule['health']}")
            key = rule["name"]
            if name == "docker-container-alerts" and key == "ContainerDown":
                key = rule["labels"]["container"]
            observed[name].add(key)
    for name, required in EXPECTED.items():
        missing = required - observed[name]
        if missing:
            raise SystemExit(f"{name} missing: {sorted(missing)}")
    urls = [urlsplit(item["url"]) for item in receivers]
    if not any(url.port == 9093 and url.path == "/api/v2/alerts" for url in urls):
        raise SystemExit("Prometheus has not discovered Alertmanager on port 9093")


def read_api(port, endpoint):
    with urlopen(f"http://127.0.0.1:{port}/api/v1/{endpoint}", timeout=5) as response:
        return json.load(response)["data"]


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--port", type=int, default=19090)
    port = parser.parse_args().port
    verify(read_api(port, "rules?type=alert")["groups"],
           read_api(port, "alertmanagers")["activeAlertmanagers"])
    print("All expected rules evaluated successfully. Alertmanager discovered.")
