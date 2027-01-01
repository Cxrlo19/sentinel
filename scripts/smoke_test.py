"""End-to-end smoke test against a fresh, disposable Sentinel demo database.

Starts no services. Run after bootstrap and before starting the live simulator.
"""
import datetime as dt
import json
import os
from pathlib import Path
from urllib.request import Request, urlopen
from urllib.error import HTTPError
import time
import uuid

root = Path(__file__).resolve().parents[1]
if (root / ".env").is_file():
    for line in (root / ".env").read_text().splitlines():
        if line and not line.startswith("#") and "=" in line:
            key, value = line.split("=", 1)
            os.environ.setdefault(key, value)
ADMIN = os.environ["SENTINEL_ADMIN_TOKEN"]
INGEST = os.environ["SENTINEL_INGEST_TOKEN"]
API = os.getenv("SMOKE_API_URL", "http://localhost:8080")
FRONTEND = os.getenv("SMOKE_FRONTEND_URL", "http://localhost:3000")

def request(method, path, token=ADMIN, payload=None, expected=200, base=API):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    req = Request(base + path, method=method, headers=headers,
                  data=None if payload is None else json.dumps(payload).encode())
    try:
        with urlopen(req, timeout=25) as response:
            status, data = response.status, response.read()
    except HTTPError as err:
        status, data = err.code, err.read()
    assert status == expected, f"{method} {path}: expected {expected}, got {status}: {data[:300]}"
    return json.loads(data) if data else None

def wait_for(base):
    for _ in range(45):
        try:
            with urlopen(base, timeout=3) as response:
                if response.status == 200:
                    return
        except OSError:
            pass
        time.sleep(2)
    raise AssertionError(f"Service did not become ready: {base}")

def main():
    wait_for(API + "/health")
    wait_for(FRONTEND)
    path = "/api/v1"
    request("GET", path + "/applications", token=None, expected=401)
    request("GET", path + "/applications", token=INGEST, expected=403)
    apps=request("GET", path + "/applications")
    name=os.getenv("SENTINEL_DEMO_APP_NAME", "Payment Service")
    app=next(a for a in apps if a["name"] == name)
    app_id=app["id"]
    ap=path + "/applications/" + app_id
    assert request("GET", ap+"/telemetry") == [], "Use a fresh demo database only."
    assert request("GET", ap+"/alerts") == [], "Use a fresh demo database only."
    models=request("GET", ap+"/models")
    assert any(m["version"]==1 and m["is_active"] for m in models)
    assert request("GET", "/api/sentinel/applications", base=FRONTEND)[0]["id"] in {a["id"] for a in apps}
    request("GET", "/api/sentinel/applications", token=None, expected=401, base=FRONTEND)

    start=dt.datetime.now(dt.timezone.utc)-dt.timedelta(minutes=5)
    def reading(offset, anomalous=False, app=app_id):
        payload={"application_id":app,"timestamp":(start+dt.timedelta(seconds=offset)).isoformat(),
                 "response_time_ms":1800 if anomalous else 150,"request_count":250,
                 "error_count":85 if anomalous else 2,"cpu_usage":98 if anomalous else 35,
                 "memory_usage":94 if anomalous else 60}
        return payload
    def ingest(payload, expected=201):
        return request("POST", path+"/telemetry", token=INGEST, payload=payload, expected=expected)
    normal=ingest(reading(0))
    first=ingest(reading(10,True))
    latest=ingest(reading(30,True))
    assert request("GET", ap+"/alerts")==[], "Two consecutive anomalies must not create an alert"
    late=ingest(reading(20,True)) # Arrives late but completes the three-latest event-time window.
    result=request("GET", ap+"/alerts")
    assert len(result)==1 and result[0]["status"]=="open", result
    alert_id=result[0]["id"]
    assert {p["telemetry_id"]:p["status"] for p in request("GET",ap+"/predictions")}=={
        normal["id"]:"normal",first["id"]:"anomaly",latest["id"]:"anomaly",late["id"]:"anomaly"}
    assert len(request("GET",ap+"/anomalies"))==3
    ingest(reading(30,True),expected=409)
    ingest(reading(40,True))
    assert len(request("GET",ap+"/alerts"))==1, "Duplicate active alert"
    alert_path=path+"/alerts/"+str(alert_id)
    ack=request("PATCH",alert_path,payload={"status":"acknowledged"})
    assert ack["status"]=="acknowledged" and ack["acknowledged_at"]
    again=request("PATCH",alert_path,payload={"status":"acknowledged"})
    assert again["acknowledged_at"]==ack["acknowledged_at"]
    request("PATCH",alert_path,token=INGEST,payload={"status":"resolved"},expected=403)
    resolved=request("PATCH","/api/sentinel/alerts/"+str(alert_id),payload={"status":"resolved"},base=FRONTEND)
    assert resolved["status"]=="resolved" and resolved["resolved_at"]
    request("PATCH",alert_path,payload={"status":"acknowledged"},expected=409)
    ingest(reading(50));ingest(reading(60,True));ingest(reading(70,True))
    assert len(request("GET",ap+"/alerts"))==1, "Normal reading must interrupt anomaly sequence"
    ingest(reading(80,True))
    assert len(request("GET",ap+"/alerts"))==2, "Resolved alert must permit later incident"
    old=dict(reading(90),timestamp=(start-dt.timedelta(days=31)).isoformat())
    ingest(old,expected=400)

    # No-model and missing-artifact outcomes are explicit, never mislabeled normal.
    new=request("POST",path+"/applications",payload={"name":"Smoke "+uuid.uuid4().hex},expected=201)
    np=path+"/applications/"+new["id"]
    ingest(reading(0,app=new["id"]))
    assert request("GET",np+"/predictions")[0]["status"]=="skipped"
    request("POST",np+"/models",payload={"version":1,"training_sample_count":5000,"evaluation_metrics":{"synthetic":True}},expected=201)
    ingest(reading(10,app=new["id"]))
    assert request("GET",np+"/predictions")[0]["status"]=="failed"
    assert request("GET",np+"/anomalies")==[]
    request("GET",ap+"/anomalies?limit=0",expected=400)
    print("End-to-end smoke passed: authentication, model registry, ingestion, late readings, duplicate prevention, alert lifecycle, prediction outcomes, retention boundary, dashboard proxy.")

if __name__ == "__main__":
    main()
