"""Browser smoke test after smoke_test.py seeded a disposable demo stack."""
import os
from pathlib import Path
from playwright.sync_api import sync_playwright, expect
from smoke_test import ADMIN, FRONTEND

with sync_playwright() as p:
    options = {"headless": True}
    executable = os.getenv("SENTINEL_CHROMIUM_PATH")
    if executable:
        options["executable_path"] = executable
    browser = p.chromium.launch(**options)
    page = browser.new_page(viewport={"width": 1440, "height": 1000})
    page.goto(FRONTEND)
    page.get_by_label("Administrator token").fill(ADMIN)
    page.get_by_role("button", name="Access dashboard").click()
    name = os.getenv("SENTINEL_DEMO_APP_NAME", "Payment Service")
    page.get_by_role("button", name=name, exact=True).click()
    expect(page.get_by_role("heading", name=name)).to_be_visible()
    expect(page.get_by_text("Response latency", exact=True)).to_be_visible()
    expect(page.get_by_text("Recent telemetry", exact=True)).to_be_visible()
    expect(page.get_by_text("Anomaly",exact=True).first).to_be_visible()
    previews = os.getenv("SENTINEL_PREVIEW_DIR")
    if previews:
        directory=Path(previews);directory.mkdir(parents=True,exist_ok=True)
        page.screenshot(path=str(directory/"dashboard.png"),full_page=True)
    page.get_by_role("button", name="Incidents").click()
    expect(page.get_by_role("heading", name="Alert history")).to_be_visible()
    expect(page.get_by_role("button",name="Acknowledge").first).to_be_visible()
    if previews:
        page.screenshot(path=str(directory/"incidents.png"),full_page=True)
    page.get_by_role("button",name="Acknowledge").first.click()
    expect(page.get_by_text("Acknowledged",exact=True).last).to_be_visible()
    browser.close()
    print("Browser smoke passed: token login, application switching, telemetry, incidents and acknowledgement.")
