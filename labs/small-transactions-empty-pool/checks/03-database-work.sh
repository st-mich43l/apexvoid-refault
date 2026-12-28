python3 - <<'PY'
from harness import Fail, friday, name, run, scan, sql

LIMIT = 12


def admit(code):
    status, _ = scan(code)
    if status != 200:
        raise Fail(f"A single scan should succeed, got {name(status)}.")


def check():
    admit("A-0001")  # Warm up, so connection setup is not counted.
    sql("SELECT pg_stat_statements_reset()")
    codes = friday(range(7, 67, 6))  # One ticket from each of ten orders.
    for code in codes:
        admit(code)
    [(statements,)] = sql(
        "SELECT coalesce(sum(calls), 0) FROM pg_stat_statements s JOIN pg_roles r ON r.oid = s.userid "
        "WHERE r.rolname = 'gatepost'"
    )
    if statements > LIMIT * len(codes):
        raise Fail(
            f"PostgreSQL ran {statements / len(codes):.0f} statements for each check-in, "
            f"BEGIN and COMMIT included. The limit is {LIMIT}."
        )


run(check)
PY
