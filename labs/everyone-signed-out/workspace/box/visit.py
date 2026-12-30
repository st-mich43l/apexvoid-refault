#!/usr/bin/env python3
"""Open one of the school's apps as a person would.

    visit library             with the session from last week
    visit library --sign-in   sign in again first
"""

import argparse
import json
import pathlib

import jwt

from school import APPS, PEOPLE, open_app, sign_in

parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
parser.add_argument("app", choices=APPS)
parser.add_argument("--user", default=PEOPLE[0], choices=PEOPLE)
parser.add_argument("--sign-in", action="store_true", help="sign in again first")
args = parser.parse_args()

if args.sign_in:
    token = sign_in(args.user, args.app)
else:
    token = json.loads(pathlib.Path("/data/sessions.json").read_text())[f"{args.user} {args.app}"]
print("Token header:", json.dumps(jwt.get_unverified_header(token)))
inside, said = open_app(args.app, token)
print(f"{args.app}: {'signed in' if inside else 'SIGNED OUT'} {json.dumps(said)}")
