import json
import sys
from typing import Dict, List, Optional

import requests

BASE_URL = "http://127.0.0.1:8080"

ENDPOINTS = [
    ("quote", "GET", "/quote?code=000001"),
    ("kline_day", "GET", "/kline?code=000001&type=day"),
    ("minute", "GET", "/minute?code=000001&date=20241108"),
    ("trade", "GET", "/trade?code=000001&date=20241108"),
    ("search", "GET", "/search?keyword=000001"),
    ("stock_info", "GET", "/stock-info?code=000001"),
    ("codes_sz", "GET", "/codes?exchange=sz"),
    ("batch_quote", "POST", "/batch-quote", {"json": {"codes": ["000001", "600519", "601318"]}}),
    ("kline_history", "GET", "/kline-history?code=000001&type=day&start_date=20241011&end_date=20241108"),
    ("index_day", "GET", "/index?code=sh000001&type=day"),
    ("index_all_day", "GET", "/index/all?code=sh000001&type=day"),
    ("market_stats", "GET", "/market-stats"),
    ("market_count", "GET", "/market-count"),
    ("stock_codes", "GET", "/stock-codes"),
    ("etf_codes", "GET", "/etf-codes"),
    ("server_status", "GET", "/server-status"),
    ("health", "GET", "/health"),
    ("etf_list", "GET", "/etf?exchange=sh&limit=10"),
    ("trade_history", "GET", "/trade-history?code=000001&date=20241108&start=0&count=200"),
    ("trade_history_full", "GET", "/trade-history/full?code=000001&start_date=2024-10-01&end_date=2024-10-08&limit=500"),
    ("minute_trade_all", "GET", "/minute-trade-all?code=000001&date=20241108"),
    ("kline_all_tdx", "GET", "/kline-all/tdx?code=000001&type=day&limit=1000"),
    ("kline_all_ths", "GET", "/kline-all/ths?code=000001&type=day&limit=1000"),
    ("workday", "GET", "/workday?date=2024-11-08&count=3"),
    ("workday_range", "GET", "/workday/range?start=2024-11-01&end=2024-11-08"),
    ("income", "GET", "/income?code=000001&start_date=2024-11-01&days=5,10,20"),
    ("tasks_list", "GET", "/tasks"),
]


def request_endpoint(
    name: str,
    method: str,
    path: str,
    extra: Optional[Dict] = None,
    timeout: Optional[int] = 25,
) -> Dict:
    url = BASE_URL + path
    kwargs = {"timeout": timeout}
    if extra:
        kwargs.update(extra)
    response = requests.request(method, url, **kwargs)
    response.raise_for_status()
    if name == "health":
        # health接口返回非标准格式
        return response.json()
    data = response.json()
    if not isinstance(data, dict) or data.get("code") != 0:
        raise RuntimeError(f"unexpected response body: {data}")
    return data


def extract_metric(payload: Dict) -> Optional[str]:
    if not isinstance(payload, dict):
        return None
    data = payload.get("data") if "data" in payload else payload
    if isinstance(data, dict):
        if "count" in data:
            return f"count={data['count']}"
        if "Count" in data:
            return f"Count={data['Count']}"
        if "total" in data:
            return f"total={data['total']}"
        if "list" in data and isinstance(data["list"], list):
            return f"items={len(data['list'])}"
    elif isinstance(data, list):
        return f"items={len(data)}"
    return None


def main() -> int:
    successes: List[str] = []
    failures: List[str] = []

    for item in ENDPOINTS:
        if len(item) == 3:
            name, method, path = item
            extra = None
        else:
            name, method, path, extra = item

        try:
            payload = request_endpoint(name, method, path, extra)
            metric = extract_metric(payload)
            successes.append(f"[OK] {name}: {metric}" if metric else f"[OK] {name}")
        except Exception as exc:  # noqa: BLE001 - simple script
            failures.append(f"[FAIL] {name}: {exc}")

    print("\n=== API endpoint test summary ===")
    for line in successes:
        print(line)
    for line in failures:
        print(line)

    if failures:
        print(f"\nPassed: {len(successes)} | Failed: {len(failures)}")
        return 1

    print(f"\nAll {len(successes)} endpoints passed")
    return 0


if __name__ == "__main__":
    sys.exit(main())

