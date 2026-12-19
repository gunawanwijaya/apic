#!/usr/bin/env python3
import base64
import hashlib
import os
import sys
import tempfile
import urllib.request
from pathlib import Path

MAX_BYTES = 32 * 1024 * 1024


def fetch_http(url: str) -> bytes:
    if os.environ.get("RESOLVER_ALLOW_HTTP") != "1":
        raise SystemExit(f"remote ref {url!r} denied (set RESOLVER_ALLOW_HTTP=1)")
    cache_dir = os.environ.get("RESOLVER_CACHE_DIR", "").strip()
    refresh = os.environ.get("RESOLVER_REFRESH") == "1"
    cache_path = None
    if cache_dir:
        cdir = Path(cache_dir)
        cdir.mkdir(parents=True, exist_ok=True)
        cache_path = cdir / (hashlib.sha256(url.encode("utf-8")).hexdigest() + ".body")
        if not refresh and cache_path.is_file():
            return cache_path.read_bytes()

    headers = {}
    if bearer := os.environ.get("BEARER_TOKEN", "").strip():
        headers["Authorization"] = f"Bearer {bearer}"
    elif basic := os.environ.get("BASIC_AUTH", "").strip():
        token = base64.b64encode(basic.encode("utf-8")).decode("ascii")
        headers["Authorization"] = f"Basic {token}"

    req = urllib.request.Request(url, headers=headers)
    with urllib.request.urlopen(req, timeout=30) as resp:
        data = resp.read(MAX_BYTES + 1)
    if len(data) > MAX_BYTES:
        raise SystemExit(f"remote ref {url!r} exceeds {MAX_BYTES} bytes")

    if cache_path is not None:
        fd, tmp = tempfile.mkstemp(prefix=".ref.", dir=cache_path.parent)
        try:
            with os.fdopen(fd, "wb") as f:
                f.write(data)
            os.chmod(tmp, 0o600)
            os.replace(tmp, cache_path)
        finally:
            if os.path.exists(tmp):
                os.unlink(tmp)
    return data


def read_local(target: str) -> bytes:
    if target.startswith("/") or "\\" in target:
        raise SystemExit(f"absolute or non-POSIX path ref {target!r} is forbidden")
    root = Path(os.environ.get("RESOLVER_ROOT", ".")).resolve()
    base = Path(os.environ.get("RESOLVER_BASE", "."))
    candidate = (root / base / target).resolve()
    try:
        candidate.relative_to(root)
    except ValueError:
        raise SystemExit(f"ref {target!r} escapes RESOLVER_ROOT {str(root)!r}")
    if not candidate.is_file():
        raise SystemExit(f"ref {target!r} not found at {str(candidate)!r}")
    data = candidate.read_bytes()
    if len(data) > MAX_BYTES:
        raise SystemExit(f"ref {target!r} exceeds {MAX_BYTES} bytes")
    return data


def main() -> None:
    if len(sys.argv) != 2 or not sys.argv[1]:
        raise SystemExit(f"usage: {sys.argv[0]} <ref-target>")
    target = sys.argv[1]
    if target.startswith(("http://", "https://")):
        payload = fetch_http(target)
    elif "://" in target:
        raise SystemExit(f"unsupported URI scheme in ref {target!r}")
    else:
        payload = read_local(target)
    sys.stdout.buffer.write(payload)


if __name__ == "__main__":
    main()
