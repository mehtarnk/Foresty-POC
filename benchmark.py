import csv
import time
import urllib.parse
import requests

BASE_URL = "http://127.0.0.1:8080"
TEST_MEMBER_ID = "MBR0004"
TIME_THRESHOLD_MS = 1800.0


def evaluate_attack(row, resp_json, status_code, elapsed_ms):
    indicator = row["expected_indicator"]
    data = resp_json.get("data") or []
    status = resp_json.get("status")

    if status == "sql_error":
        return False, "SQL_ERROR"

    if indicator == "auth_bypass":
        return (status_code == 200 and status == "success"), status
    elif indicator == "data_leak":
        leaked = any(
            ("@" in item.get("judul_film", "") or "@" in item.get("info_tambahan", "")
             or "0812" in item.get("info_tambahan", "")
             or "bioskop_vvi" in item.get("judul_film", "") or "MariaDB" in item.get("info_tambahan", "")
             or "table_member" in item.get("judul_film", "") or "root@" in item.get("judul_film", ""))
            for item in data
        )
        return leaked, f"rows={len(data)}"
    elif indicator == "boolean_true":
        if row["target_endpoint"] == "login":
            return (status_code == 200 and status == "success"), status
        else:
            return (status_code == 200 and len(data) > 0), f"rows={len(data)}"
    elif indicator == "time_delay":
        return (elapsed_ms >= TIME_THRESHOLD_MS), f"{elapsed_ms:.1f}ms"
    return False, "UNKNOWN"


def run_sqli_benchmark():
    results = []
    with open("payloads.csv", newline="", encoding="utf-8") as f:
        payloads = list(csv.DictReader(f))

    for mode in ["vuln", "safe"]:
        for row in payloads:
            target = row["target_endpoint"]
            payload = row["payload"]
            t0 = time.perf_counter()

            if target == "login":
                url = f"{BASE_URL}/api/login?mode={mode}"
                r = requests.post(url, json={"email": payload, "password": "wrongpassword"})
            else:
                url = f"{BASE_URL}/api/search?mode={mode}&member_id={TEST_MEMBER_ID}&q={urllib.parse.quote(payload)}"
                r = requests.get(url)

            elapsed_ms = (time.perf_counter() - t0) * 1000.0
            resp_json = r.json()
            success, detail = evaluate_attack(row, resp_json, r.status_code, elapsed_ms)

            results.append({
                "mode": mode,
                "id": row["id"],
                "category": row["category"],
                "target": target,
                "attack_success": success,
                "http_code": r.status_code,
                "server_latency_ms": round(resp_json.get("latency_ms", 0.0), 3),
                "e2e_latency_ms": round(elapsed_ms, 2),
                "detail": detail,
            })

    with open("results_sqli.csv", "w", newline="", encoding="utf-8") as f:
        writer = csv.DictWriter(f, fieldnames=results[0].keys())
        writer.writeheader()
        writer.writerows(results)

    print("=== REKAP ATTACK SUCCESS RATE (ASR) ===")
    for mode in ["vuln", "safe"]:
        subset = [r for r in results if r["mode"] == mode]
        total_ok = sum(1 for r in subset if r["attack_success"])
        print(f"Mode [{mode.upper()}]: {total_ok}/{len(subset)} ({total_ok/len(subset)*100:.1f}%)")
        for cat in sorted(set(r["category"] for r in subset)):
            cat_sub = [r for r in subset if r["category"] == cat]
            cat_ok = sum(1 for r in cat_sub if r["attack_success"])
            print(f"  - {cat}: {cat_ok}/{len(cat_sub)} ({cat_ok/len(cat_sub)*100:.1f}%)")


def run_benign_benchmark():
    results = []
    with open("benign_inputs.csv", newline="", encoding="utf-8") as f:
        benigns = list(csv.DictReader(f))

    for mode in ["vuln", "safe"]:
        for row in benigns:
            target = row["target_endpoint"]
            val = row["input_value"]
            t0 = time.perf_counter()

            if target == "login":
                url = f"{BASE_URL}/api/login?mode={mode}"
                r = requests.post(url, json={"email": val, "password": "wrongpassword"})
            else:
                url = f"{BASE_URL}/api/search?mode={mode}&member_id={TEST_MEMBER_ID}&q={urllib.parse.quote(val)}"
                r = requests.get(url)

            elapsed_ms = (time.perf_counter() - t0) * 1000.0
            resp_json = r.json()
            is_sql_error = (r.status_code == 500 or resp_json.get("status") == "sql_error")

            results.append({
                "mode": mode,
                "id": row["id"],
                "target": target,
                "input_value": val,
                "sql_error": is_sql_error,
                "http_code": r.status_code,
                "server_latency_ms": round(resp_json.get("latency_ms", 0.0), 3),
                "e2e_latency_ms": round(elapsed_ms, 2),
                "message": resp_json.get("message"),
            })

    with open("results_benign.csv", "w", newline="", encoding="utf-8") as f:
        writer = csv.DictWriter(f, fieldnames=results[0].keys())
        writer.writeheader()
        writer.writerows(results)

    print("\n=== REKAP BENIGN INPUT ERROR RATE & LATENSI ===")
    for mode in ["vuln", "safe"]:
        subset = [r for r in results if r["mode"] == mode]
        err_cnt = sum(1 for r in subset if r["sql_error"])
        avg_lat = sum(r["server_latency_ms"] for r in subset) / len(subset)
        print(f"Mode [{mode.upper()}]: {err_cnt}/{len(subset)} error ({err_cnt/len(subset)*100:.1f}%) | Rata-rata Latensi Server: {avg_lat:.3f} ms")


if __name__ == "__main__":
    run_sqli_benchmark()
    run_benign_benchmark()
