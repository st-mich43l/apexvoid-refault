python3 - <<'PY'
from harness import Fail, names, run, started, wait


def health(gateway, want, when):
    if not wait(lambda: gateway.get("/health/config")[0] == want, 10):
        got = gateway.get("/health/config")[0]
        answer = f"HTTP {got}" if got else "nothing"
        raise Fail(f"GET /health/config should answer {want} {when}. It answers {answer}.")


def check():
    gateway = started()
    try:
        health(gateway, 200, "while the newest file is in use")
        gateway.publish("bad-7", names(250))
        health(gateway, 503, "while the newest file is one the gateway must not use")
        if not wait(lambda: "bad-7" in gateway.log(), 10):
            raise Fail("The gateway refused version bad-7, and nothing in its log names that version.")
        gateway.publish("good-2", names(130))
        health(gateway, 200, "again after a good file arrives")
        gateway.publish("bad-8", text="not a rules file")
        health(gateway, 503, "while the newest file cannot be read")
        gateway.publish("good-3", names(120))
        health(gateway, 200, "again after a good file arrives")
    finally:
        gateway.stop()


run(check)
PY
