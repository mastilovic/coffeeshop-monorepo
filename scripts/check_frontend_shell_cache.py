#!/usr/bin/env python3
"""Assert the frontend nginx shell and fingerprinted assets use the cache policy.

Stdlib only. Starts nginx:alpine with coffeeshop-frontend/nginx.conf and a
fixture tree, then checks the responses described in the frontend-shell-cache
spec. Exits 0 when every response matches. Exits 1 otherwise.
"""

from __future__ import annotations

import re
import subprocess
import tempfile
import time
import urllib.error
import urllib.request
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[1]
NGINX_CONF = REPO_ROOT / "coffeeshop-frontend" / "nginx.conf"
FRONTEND_CI = REPO_ROOT / ".github/workflows/frontend-ci.yml"
STAGING_CI = REPO_ROOT / ".github/workflows/ci-cd-staging.yml"
RUN_COMMAND = "python3 scripts/check_frontend_shell_cache.py"
SCRIPT_PATH = "scripts/check_frontend_shell_cache.py"

SHELL_BODY = "<!doctype html><title>shell</title>FRONTEND_SHELL_FIXTURE"
FAVICON_BODY = "FAVICON_FIXTURE"
HASHED_JS = "main-VWF5WWI3.js"
HASHED_JS_BODY = "console.log('hashed-js');\n"
HASHED_CSS = "styles-ABCD1234.css"
HASHED_CSS_BODY = "body{color:red}\n"
MISSING_JS = "main-ZZZZZZZ1.js"
MISSING_CSS = "styles-ZZZZZZZ1.css"
IMMUTABLE = "public, max-age=31536000, immutable"
SHELL_CACHE = "no-cache"


def fetch(base: str, path: str) -> tuple[int, str, str]:
    request = urllib.request.Request(base + path)
    try:
        with urllib.request.urlopen(request, timeout=5) as response:
            body = response.read().decode("utf-8", errors="replace")
            cache = response.headers.get("Cache-Control") or ""
            return response.status, cache, body
    except urllib.error.HTTPError as error:
        body = error.read().decode("utf-8", errors="replace")
        cache = error.headers.get("Cache-Control") or ""
        return error.code, cache, body


def header_is(actual: str, expected: str) -> bool:
    return actual.strip().lower() == expected.lower()


def assert_shell(errors: list[str], base: str, path: str) -> None:
    status, cache, body = fetch(base, path)
    if status != 200 or body != SHELL_BODY:
        errors.append(f"{path}: expected 200 shell, got {status} body={body!r}")
    if not header_is(cache, SHELL_CACHE):
        errors.append(f"{path}: expected Cache-Control {SHELL_CACHE!r}, got {cache!r}")


def assert_immutable_asset(errors: list[str], base: str, path: str, expected_body: str) -> None:
    status, cache, body = fetch(base, path)
    if status != 200 or body != expected_body:
        errors.append(f"{path}: expected 200 asset, got {status} body={body!r}")
    if not header_is(cache, IMMUTABLE):
        errors.append(f"{path}: expected Cache-Control {IMMUTABLE!r}, got {cache!r}")


def assert_missing_asset(errors: list[str], base: str, path: str) -> None:
    status, _cache, body = fetch(base, path)
    if status != 404:
        errors.append(f"{path}: expected 404, got {status}")
    if body == SHELL_BODY:
        errors.append(f"{path}: missing asset body is the HTML shell")


def assert_not_immutable_file(errors: list[str], base: str, path: str, expected_body: str) -> None:
    status, cache, body = fetch(base, path)
    if status != 200 or body != expected_body:
        errors.append(f"{path}: expected 200 file, got {status} body={body!r}")
    if header_is(cache, IMMUTABLE):
        errors.append(f"{path}: must not use immutable cache, got {cache!r}")


def assert_api_not_shell(errors: list[str], base: str) -> None:
    path = "/api/v2/auth/login"
    status, cache, body = fetch(base, path)
    if body == SHELL_BODY:
        errors.append(f"{path}: response body is the HTML shell (status {status})")
    if header_is(cache, IMMUTABLE):
        errors.append(f"{path}: must not use immutable cache, got {cache!r}")


def container_logs(name: str) -> str:
    logs = subprocess.run(["docker", "logs", name], capture_output=True, text=True)
    return (logs.stderr or logs.stdout).strip()


def wait_until_ready(base: str) -> None:
    deadline = time.time() + 20
    last_error: Exception | None = None
    while time.time() < deadline:
        try:
            fetch(base, "/")
            return
        except Exception as error:  # noqa: BLE001 - surface any startup failure
            last_error = error
            time.sleep(0.3)
    raise RuntimeError(f"nginx did not accept connections: {last_error}")


def check_nginx(conf: Path) -> list[str]:
    if not conf.is_file():
        return [f"{conf}: file not found"]

    errors: list[str] = []
    with tempfile.TemporaryDirectory(prefix="frontend-shell-cache-") as raw_root:
        root = Path(raw_root)
        (root / "index.html").write_text(SHELL_BODY, encoding="utf-8")
        (root / HASHED_JS).write_text(HASHED_JS_BODY, encoding="utf-8")
        (root / HASHED_CSS).write_text(HASHED_CSS_BODY, encoding="utf-8")
        (root / "favicon.png").write_text(FAVICON_BODY, encoding="utf-8")

        name = f"frontend-shell-cache-{time.time_ns()}"
        run = subprocess.run(
            [
                "docker",
                "run",
                "-d",
                "--name",
                name,
                "--add-host",
                "backend:127.0.0.1",
                "-p",
                "127.0.0.1::80",
                "-v",
                f"{conf}:/etc/nginx/conf.d/default.conf:ro",
                "-v",
                f"{root}:/usr/share/nginx/html:ro",
                "nginx:alpine",
            ],
            capture_output=True,
            text=True,
        )
        if run.returncode != 0:
            detail = (run.stderr or run.stdout).strip()
            return [f"docker run failed: {detail or 'nginx:alpine did not start'}"]

        try:
            port = subprocess.run(
                ["docker", "port", name, "80/tcp"],
                capture_output=True,
                text=True,
            )
            if port.returncode != 0:
                detail = (port.stderr or port.stdout or container_logs(name)).strip()
                return [f"nginx did not stay running: {detail}"]
            host_port = port.stdout.strip().rsplit(":", 1)[-1]
            base = f"http://127.0.0.1:{host_port}"
            try:
                wait_until_ready(base)
            except RuntimeError as error:
                return [f"{error}\n{container_logs(name)}"]

            for path in ("/", "/index.html", "/privacy-policy"):
                assert_shell(errors, base, path)
            assert_immutable_asset(errors, base, f"/{HASHED_JS}", HASHED_JS_BODY)
            assert_immutable_asset(errors, base, f"/{HASHED_CSS}", HASHED_CSS_BODY)
            assert_missing_asset(errors, base, f"/{MISSING_JS}")
            assert_missing_asset(errors, base, f"/{MISSING_CSS}")
            assert_not_immutable_file(errors, base, "/favicon.png", FAVICON_BODY)
            assert_api_not_shell(errors, base)
        finally:
            subprocess.run(["docker", "rm", "-f", name], capture_output=True, text=True)
    return errors


def job_block(text: str, job_name: str) -> str:
    """Return the indented body of a top-level jobs.<name> block."""
    marker = f"  {job_name}:"
    start = text.find(marker)
    if start < 0:
        raise SystemExit(f"job '{job_name}' not found")
    body_start = start + len(marker)
    next_job = re.search(r"\n  [A-Za-z0-9_-]+:", text[body_start:])
    end = body_start + next_job.start() if next_job else len(text)
    return text[body_start:end]


def check_workflows() -> list[str]:
    errors: list[str] = []
    frontend_ci = FRONTEND_CI.read_text(encoding="utf-8")
    staging = STAGING_CI.read_text(encoding="utf-8")

    if RUN_COMMAND not in job_block(frontend_ci, "build"):
        errors.append(f"{FRONTEND_CI}: build job does not run {RUN_COMMAND}")

    header = frontend_ci.split("\njobs:", 1)[0]
    if SCRIPT_PATH not in header:
        errors.append(f"{FRONTEND_CI}: pull_request paths omit {SCRIPT_PATH}")

    if RUN_COMMAND not in job_block(staging, "frontend-test"):
        errors.append(f"{STAGING_CI}: frontend-test job does not run {RUN_COMMAND}")
    return errors


def main() -> int:
    docker = subprocess.run(["docker", "info"], capture_output=True, text=True)
    if docker.returncode != 0:
        detail = (docker.stderr or docker.stdout).strip()
        raise SystemExit(f"docker is required to check the frontend shell cache: {detail}")

    nginx_errors = check_nginx(NGINX_CONF)
    if not nginx_errors:
        print(f"{NGINX_CONF}: shell revalidates and fingerprinted assets are immutable")
    workflow_errors = check_workflows()
    errors = nginx_errors + workflow_errors
    if errors:
        for error in errors:
            print(error)
        return 1

    print("frontend shell cache check passed")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
