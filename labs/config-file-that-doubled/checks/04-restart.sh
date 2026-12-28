python3 - <<'PY'
from harness import Fail, names, run, started, wait


def check():
    gateway = started()
    try:
        gateway.publish("bad-1", names(120) * 2)
        gateway.settle()
        gateway.stop()
        if not gateway.start():
            raise Fail("Restarted while a file with 240 signals was published, the gateway did not stay up.")
        if not gateway.uses("good-1", 120):
            raise Fail(
                "Restarted while a file with 240 signals was published, the gateway did not answer unlocks "
                f"from the last good file (version good-1, 120 signals). It answers with {gateway.in_use()}."
            )
        if not wait(lambda: gateway.get("/health/config")[0] == 503, 10):
            raise Fail("After that restart, GET /health/config did not answer 503 although the newest file is bad.")
    finally:
        gateway.stop()


run(check)
PY
