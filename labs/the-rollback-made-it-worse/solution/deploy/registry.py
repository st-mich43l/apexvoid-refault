"""What the tool knows about builds and routes, from the platform."""

import json
import os
import urllib.error
import urllib.request

PLATFORM = os.environ.get("PLATFORM_URL", "http://platform:8000")


def call(path, data=None, method="GET"):
    body = None if data is None else json.dumps(data).encode()
    request = urllib.request.Request(PLATFORM + path, data=body, method=method)
    with urllib.request.urlopen(request, timeout=5) as response:
        return json.load(response)


def builds():
    """The production builds, in the order they were built.

    The platform ignores a parameter it does not know, so what comes back is
    checked here as well.
    """
    listed = call("/builds?environment=production")["builds"]
    return [build for build in listed if build["environment"] == "production"]


def can_serve(build_id):
    """Asks the build itself. A list only says what somebody recorded."""
    try:
        call(f"/builds/{build_id}/ping")
    except urllib.error.HTTPError:
        return False
    return True


def number(version):
    return int(version.lstrip("v"))


def find(version):
    """The id of a build of a version that has shown it can serve."""
    for build in builds():
        if build["version"] == version and can_serve(build["id"]):
            return build["id"]
    raise SystemExit(f"there is no build of {version} that can serve; nothing was changed")


def version_of(build_id):
    for build in builds():
        if build["id"] == build_id:
            return build["version"]
    raise SystemExit(f"there is no build {build_id}")


def routes():
    return call("/routes")


def set_routes(table):
    return call("/routes", table, "PUT")
