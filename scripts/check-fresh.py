"""Exercise the locally built image with an isolated Compose project and empty volumes."""

import http.client
import json
import os
from pathlib import Path
import secrets
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]
project = "newport-check-" + secrets.token_hex(6)
admin = "preview@newport.local"
password = secrets.token_hex(16)
env = dict(os.environ, ADMIN_EMAIL=admin, ADMIN_PASSWORD=password, NEWPORT_PORT="0")
for key in ("POSTGRES_PASSWORD", "REDIS_PASSWORD", "JWT_SECRET", "TOTP_ENCRYPTION_KEY"):
    env[key] = secrets.token_hex(32)


def compose(*args):
    return subprocess.check_output(
        ["docker", "compose", "--env-file", os.devnull, "-f", "compose.yaml", "-p", project, *args],
        env=env, cwd=ROOT, text=True,
    ).strip()


def check(port):
    token = None

    def request(path, payload=None, expect=200):
        headers = {"Content-Type": "application/json"}
        if token:
            headers["Authorization"] = "Bearer " + token
        conn = http.client.HTTPConnection("127.0.0.1", port, timeout=20)
        try:
            body = json.dumps(payload) if payload is not None else None
            conn.request("POST" if body else "GET", path, body, headers)
            response = conn.getresponse()
            raw = response.read()
            print(response.status, path)
            if response.status != expect:
                raise RuntimeError(f"{path} expected {expect}, got {response.status}")
            if not path.startswith("/api/"):
                assert b'<script' in raw
                return
            data = json.loads(raw)
            if expect == 200:
                assert data["code"] == 0, path
                return data["data"]
            return data
        finally:
            conn.close()

    for page in ("/", "/register", "/login", "/admin/groups"):
        request(page)
    settings = request("/api/v1/settings/public")
    assert settings["site_name"] == "Newport（新港）"
    request("/api/v1/admin/groups", expect=401)
    token = request("/api/v1/auth/login", {"email": admin, "password": password})["access_token"]
    assert request("/api/v1/admin/compliance")["required"]
    for route in ("dashboard/stats", "dashboard/snapshot-v2", "groups", "groups/all",
                  "groups/usage-summary", "groups/capacity-summary", "groups/live-capability"):
        request("/api/v1/admin/" + route)
    for action in ("settings", "payment/config", "accounts", "users"):
        request("/api/v1/admin/" + action, expect=423)
    before = request("/api/v1/admin/groups")["total"]
    print("Initial group count:", before)
    locked = request("/api/v1/admin/groups", {"name": "preview-test"}, expect=423)
    assert locked["code"] == "ADMIN_COMPLIANCE_ACK_REQUIRED"
    assert request("/api/v1/admin/compliance")["required"]
    assert request("/api/v1/admin/groups")["total"] == before

    # Only seed the throwaway database. Never change registration on the real site.
    compose("exec", "-T", "postgres", "psql", "-U", "sub2api", "-d", "sub2api", "-v", "ON_ERROR_STOP=1",
            "-c", "INSERT INTO settings (key, value, updated_at) VALUES ('registration_enabled', 'true', now()) "
                  "ON CONFLICT (key) DO UPDATE SET value = 'true'")
    token = None
    signup = request("/api/v1/auth/register", {"email": "test@example.com", "password": secrets.token_hex(16)})
    assert signup["user"]["role"] == "user"
    token = signup["access_token"]
    request("/api/v1/admin/groups", expect=403)
    request("/api/v1/admin/payment/shop/products", expect=403)
    assert request("/api/v1/payment/shop/products") == []
    assert request("/api/v1/payment/shop/orders") == []
    request("/api/v1/payment/shop/orders/1/reveal", {}, expect=404)
    if "--shop" in sys.argv:
        subprocess.run(["docker", "run", "--rm", "--network", project + "_default",
                        "-e", "NEWPORT_TEST_DB_PASSWORD", "newport-shop-check:dev"],
                       env=dict(env, NEWPORT_TEST_DB_PASSWORD=env["POSTGRES_PASSWORD"]), check=True)


if __name__ == "__main__":
    try:
        compose("up", "-d", "--no-build", "--pull", "never", "--wait", "--wait-timeout", "180")
        address, port = compose("port", "sub2api", "8080").rsplit(":", 1)
        assert address == "127.0.0.1"
        check(int(port))
    finally:
        # Only discard volumes belonging to the randomly named test project.
        compose("down", "--volumes")
