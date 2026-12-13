"""Check the dev app (build-app.sh --dev): one fake-CLI run, then the quit route.

The launcher starts the backend with the bundled fake CLI and its separate
-dev data root. The check imports a fixture, approves page 1 with three claude
voters, waits for the review item, and then exercises the Apple Event quit
route through a loopback dashboard tab while the review waits.
"""

import contextlib
import http.client
import json
import os
from pathlib import Path
import plistlib
import secrets
import signal
import stat
import subprocess
import sys
import tempfile
import time
from urllib.parse import urlsplit

OUT = Path(os.environ.get("PEP_BUILD_OUT", Path(__file__).resolve().parent / "out"))
BUNDLE = OUT / "Paper-EaTER-PANnel.app"
APP = BUNDLE / "Contents/MacOS/Launcher"
FIXTURE = Path(__file__).resolve().parents[2] / "testdata/fixtures/arxiv-2612.17337v1.pdf"
TOKEN = OUT / "token"
LOG = OUT / "launcher.log"
BUNDLE_ID = plistlib.loads((BUNDLE / "Contents/Info.plist").read_bytes())["CFBundleIdentifier"]


def until(description, probe, seconds=10):
    deadline = time.monotonic() + seconds
    while time.monotonic() < deadline:
        value = probe()
        if value:
            return value
        time.sleep(0.05)
    raise TimeoutError(description)


class Dashboard:
    def __init__(self, origin, token):
        url = urlsplit(origin)
        if url.scheme != "http" or url.hostname != "127.0.0.1" or not url.port:
            raise ValueError("invalid loopback handshake")
        self.port = url.port
        self.headers = {"X-App-Token": token, "Origin": origin}

    def api(self, path, body=None, content_type="application/json"):
        if body is not None and content_type == "application/json":
            body = json.dumps(body)
        with contextlib.closing(http.client.HTTPConnection("127.0.0.1", self.port, timeout=30)) as conn:
            conn.request("GET" if body is None else "POST", "/api/" + path, body,
                         {**self.headers, "Content-Type": content_type})
            response = conn.getresponse()
            if response.status not in (200, 204):
                raise RuntimeError(f"{path} returned {response.status}")
            data = response.read()
            return json.loads(data) if data else None

    def upload(self, pdf):
        boundary = secrets.token_hex(16)
        body = (f'--{boundary}\r\nContent-Disposition: form-data; name="file"; filename="{pdf.name}"\r\n'
                "Content-Type: application/pdf\r\n\r\n").encode() + pdf.read_bytes() + f"\r\n--{boundary}--\r\n".encode()
        batch = self.api("batch/open", body, f"multipart/form-data; boundary={boundary}")
        row = batch["rows"][0]
        result = self.api("batch/register", {"batch": batch["id"], "request": secrets.token_hex(16),
                          "decisions": [{"row": row["id"], "action": "register"}]})
        return {"digest": result["entries"][0], "source": row["digest"]}

    @contextlib.contextmanager
    def tab(self):
        with contextlib.closing(http.client.HTTPConnection("127.0.0.1", self.port, timeout=10)) as conn:
            conn.request("GET", "/api/events", headers={**self.headers, "X-Client": "tab"})
            with conn.getresponse() as events:
                if events.status != 200:
                    raise RuntimeError(f"SSE returned {events.status}")
                yield events

    def answer_quit(self, events, choice):
        cmd = ["osascript", "-e", f'tell application id "{BUNDLE_ID}" to quit']
        script = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
        event = ""
        deadline = time.monotonic() + 12
        try:
            while time.monotonic() < deadline:
                if script.poll() not in (None, 0):
                    raise RuntimeError(script.stderr.read().strip())
                line = events.readline()
                if not line:
                    raise EOFError("tab disconnected before quit question")
                if line.startswith(b"event: "):
                    event = line[7:].strip().decode()
                if event == "ask" and line.startswith(b"data: "):
                    question = json.loads(line[6:])
                    self.api("answer", {"id": question["id"], "choice": choice})
                    break
            else:
                raise TimeoutError("tab did not receive the quit question")
            _, error = script.communicate(timeout=12)
            if script.returncode and not (choice != "stop" and "(-128)" in error):
                raise RuntimeError(error.strip())
        finally:
            if script.poll() is None:
                script.kill()
            script.communicate()


def check(results):
    with (BUNDLE / "Contents/Info.plist").open("rb") as f:
        if plistlib.load(f).get("PEPDevFakeCLI") is not True:
            raise RuntimeError("not a dev build; run build-app.sh --dev first")
    if not (BUNDLE / "Contents/Resources/fakecli/fakecli").is_file():
        raise RuntimeError("dev build lacks Resources/fakecli/fakecli")
    if TOKEN.exists():
        raise RuntimeError("existing out/token; another automated launch may own it")
    existing = subprocess.run(["lsappinfo", "find", f"bundleID={BUNDLE_ID}"],
                              capture_output=True, text=True, check=True)
    if existing.stdout.strip():
        raise RuntimeError("the product app is already running")
    offset = LOG.stat().st_size if LOG.exists() else 0

    def records(kind):
        if not LOG.exists():
            return []
        with LOG.open("rb") as stream:
            stream.seek(offset)
            return [r for line in stream if line.endswith(b"\n")
                    and (r := json.loads(line))["kind"] == kind]

    # A separate process group lets failure cleanup reach our child backend too.
    with tempfile.TemporaryDirectory() as home, tempfile.TemporaryFile(mode="w+") as errors:
        run_app(results, records, errors, Path(home))


def run_app(results, records, errors, home):
    app = subprocess.Popen([APP, "--no-browser", "--expose-token"],
                           start_new_session=True, stderr=errors, text=True, env={**os.environ, "HOME": str(home)})

    def alive():
        if app.poll() is not None:
            errors.seek(0)
            raise RuntimeError(f"launcher exited {app.returncode}: {errors.read()[-1200:]}")
        return True

    backend_pid = None
    try:
        def handshake():
            alive()
            if TOKEN.exists() and TOKEN.stat().st_size:
                if stat.S_IMODE(TOKEN.stat().st_mode) != 0o600:
                    raise RuntimeError("token permissions differ from 0600")
                return TOKEN.read_text().split()

        tab = Dashboard(*until("launcher handshake timed out", handshake))
        until("spine failed to connect", lambda: tab.api("lifecycle")["spines"] == 1)
        backend_pid = records("backend-start")[-1]["pid"]
        run_fake(tab, results, home / "Library/Application Support/Paper-EaTER-PANnel-dev")
        with tab.tab() as events:
            tab.answer_quit(events, "cancel")
            until("cancel was not applied", lambda: any(r["choice"] == "cancel" and r["applied"]
                  for r in records("answer")))
            results["cancel_kept_running"] = alive() and tab.api("lifecycle")["phase"] == "waiting"
            if not results["cancel_kept_running"]:
                raise RuntimeError("work stopped after cancel")
            closed = time.monotonic()
        until("tab-closed did not reach launcher", lambda: records("tab-closed-received"))
        delay = time.monotonic() - closed
        results["tab_closed_seconds"] = round(delay, 2)
        if delay < 4.8 or delay > 9:
            raise RuntimeError("tab-closed outside grace window")

        with tab.tab() as events:
            tab.answer_quit(events, "background")
            until("background choice was not applied", lambda: tab.api("lifecycle")["background"])
            results["background_kept_running"] = alive()

        # An explicit background decision suppresses subsequent last-tab notices.
        time.sleep(5.5)
        if len(records("tab-closed-received")) != 1:
            raise RuntimeError("unexpected tab-closed after background")
        with tab.tab() as events:
            tab.answer_quit(events, "stop")
        if app.wait(timeout=12) != 0:
            raise RuntimeError(f"launcher exited {app.returncode}")
        try:
            os.kill(backend_pid, 0)
        except ProcessLookupError:
            results["backend_and_launcher_exited"] = True
        else:
            raise RuntimeError("backend still running")
    finally:
        if app.poll() is None and backend_pid is not None:
            with contextlib.suppress(ProcessLookupError):
                os.kill(backend_pid, signal.SIGTERM)
            try:
                app.wait(timeout=8)
            except subprocess.TimeoutExpired:
                pass
        try:
            os.killpg(app.pid, signal.SIGTERM)
            try:
                app.wait(timeout=8)
            finally:
                with contextlib.suppress(ProcessLookupError):
                    os.killpg(app.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        finally:
            app.wait()
            TOKEN.unlink(missing_ok=True)


def run_fake(tab, results, dev_root):
    """Import the fixture and run page 1 with three fake claude voters."""
    profile = tab.api("profiles", {"name": "Fixture owner", "scope": tab.api("profiles")["scope"]})
    tab.headers["X-Profile-Scope"] = profile["scope"]
    routes = {r["cli"]: r for r in tab.api("routes")}
    claude = routes.get("claude")
    if not claude or not claude["available"]:
        raise RuntimeError(f"fake claude route unavailable: {claude}")
    upload = tab.upload(FIXTURE)
    paper = upload["digest"]
    if not (dev_root / "profile-workspace-v1" / "papers" / upload["source"] / "source.pdf").is_file():
        raise RuntimeError("the paper is not under the -dev data root")
    route = {k: claude[k] for k in ("cli", "model", "effort") if claude.get(k)}
    draft = tab.api("plans", {"paper": paper, "pages": [1],
                              "kinds": {"page": {"routes": [route], "repeats": 3}}})
    if draft["callCount"] != 3:
        raise RuntimeError(f"planned {draft['callCount']} calls, expected 3")
    if tab.api("lifecycle")["planned"] != 0:
        raise RuntimeError("calls were dispatched before approval")
    tab.api(f"plans/{draft['runId']}/approve", {"displayedDigest": draft["digest"]})

    def completed_review():
        state = tab.api("lifecycle")
        if (state["phase"] == "waiting" and state["planned"] == state["done"] == 3
                and state["reviewsWaiting"] > 0):
            return state

    state = until("the fake run did not produce a waiting review", completed_review, seconds=60)
    review = tab.api(f"review?paper={paper}")
    # The pipeline snapshot keeps Go field names (Runs, Pages, Items).
    run = next(r for r in review["Runs"] if r["RunID"] == draft["runId"])
    kinds = [i["Kind"] for p in run["Pages"] for i in p["Items"] or []]
    if "no-majority" not in kinds:
        raise RuntimeError(f"page 1 items {kinds}, expected no-majority")
    results["fake_run"] = {"calls": state["done"], "reviewsWaiting": state["reviewsWaiting"], "items": kinds}


if __name__ == "__main__":
    if len(sys.argv) != 1:
        sys.exit("usage: python3 build/macos/check-launcher.py")
    result = {}
    try:
        check(result)
    except Exception as exc:
        result["error"] = str(exc)
    result["ok"] = "error" not in result
    print(json.dumps(result))
    sys.exit(0 if result["ok"] else 1)
