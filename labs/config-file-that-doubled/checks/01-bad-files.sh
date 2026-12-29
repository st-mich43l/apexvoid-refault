python3 - <<'PY'
from harness import Fail, names, run, started

CUT_SHORT = '{"version": "bad-4", "signals": [{"name": "trips_age", "wei'
BAD = [
    ("a file with 240 signals", {"version": "bad-1", "signals": names(120) * 2}),
    ("a file that lists the same signal names more than once", {"version": "bad-2", "signals": names(60) * 2}),
    ("a file with 250 different signals", {"version": "bad-3", "signals": names(250)}),
    ("a file that stops half way through", {"version": "bad-4", "text": CUT_SHORT}),
    ("a file with no signals at all", {"version": "bad-5", "signals": []}),
]


def check():
    gateway = started()
    try:
        for what, file in BAD:
            gateway.publish(**file)
            gateway.settle()
            if not gateway.alive():
                raise Fail(f"Given {what}, the gateway process exited.")
            if gateway.in_use() != ("good-1", 120):
                raise Fail(
                    f"Given {what}, the gateway stopped answering from the last good file "
                    f"(version good-1, 120 signals). It now answers with {gateway.in_use()}."
                )
    finally:
        gateway.stop()


run(check)
PY
