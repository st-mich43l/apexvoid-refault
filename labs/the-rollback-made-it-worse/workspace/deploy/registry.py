"""What the tool knows about builds and routes, from the platform."""

import json
import os
import urllib.request

PLATFORM = os.environ.get("PLATFORM_URL", "http://platform:8000")


def call(path, data=None, method="GET"):
    body = None if data is None else json.dumps(data).encode()
    request = urllib.request.Request(PLATFORM + path, data=body, method=method)
    with urllib.request.urlopen(request, timeout=5) as response:
        return json.load(response)


def builds():
    """The production builds, in the order they were built."""
    return call("/builds?env=production")["builds"]


def number(version):
    return int(version.lstrip("v"))


def find(version):
    """The id of the build of a version."""
    for build in builds():
        if build["version"] == version:
            return build["id"]
    raise SystemExit(f"there is no build of {version}")


def version_of(build_id):
    for build in builds():
        if build["id"] == build_id:
            return build["version"]
    raise SystemExit(f"there is no build {build_id}")


def version_before(version):
    older = sorted({b["version"] for b in builds() if number(b["version"]) < number(version)}, key=number)
    if not older:
        raise SystemExit(f"there is nothing before {version}")
    return older[-1]


def routes():
    return call("/routes")


def set_routes(table):
    return call("/routes", table, "PUT")
