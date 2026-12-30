#!/bin/sh
# Runs inside the Git server: takes a folder as a tar stream, commits it as the
# new state of the repository and prints the commit.
set -eu
export HOME=/tmp
cd /tmp
[ -d clone ] || git clone -q /repos/shop.git clone 2> /dev/null
cd clone
git config user.name "you"
git config user.email "you@wrenfield.test"
git rm -rqf --ignore-unmatch . > /dev/null
# -o: keep our ownership, not that of the folder that was sent.
tar -xof -
git add -A
git diff --cached --quiet || git commit -qm "${1:-Change the shop}"
git push -q origin HEAD:main 2> /dev/null
git rev-parse HEAD
