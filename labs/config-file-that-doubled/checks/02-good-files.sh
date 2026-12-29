python3 - <<'PY'
from harness import Fail, names, run, started


def check():
    gateway = started()
    try:
        gateway.publish("bad-1", names(120) * 2)
        gateway.settle()
        if not gateway.alive():
            raise Fail("Given a file with 240 signals, the gateway process exited, so it never saw the next file.")
        for version, count in (("good-2", 130), ("good-3", 200), ("good-4", 1)):
            gateway.publish(version, names(count))
            if not gateway.uses(version, count):
                raise Fail(f"A good file of {count} signals, version {version}, was not taken into use within 10 s.")
    finally:
        gateway.stop()


run(check)
PY
