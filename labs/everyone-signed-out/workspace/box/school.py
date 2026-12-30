"""Talking to the school's sign-in service and apps."""

import json
import urllib.error
import urllib.request

APPS = ("library", "lunch", "timetable", "grades")
PEOPLE = ("amara", "bo", "chidi")


def sign_in(user, app):
    wanted = json.dumps({"user": user, "app": app}).encode()
    with urllib.request.urlopen("http://signin:8000/login", wanted, timeout=5) as response:
        return json.load(response)["token"]


def open_app(app, token):
    """Returns whether the app let the person in, and what it said."""
    request = urllib.request.Request(f"http://{app}:8000/me", headers={"Authorization": f"Bearer {token}"})
    try:
        with urllib.request.urlopen(request, timeout=5) as response:
            return True, json.load(response)
    except urllib.error.HTTPError as error:
        return False, json.load(error)
