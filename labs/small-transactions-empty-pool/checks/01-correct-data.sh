python3 - <<'PY'
import hashlib

from harness import Fail, friday, name, run, scan, sql, summary, together


def compare(code, got):
    """Compares one answer with what the database holds."""
    [(holder, seat, order_id, event)] = sql(
        "SELECT holder, seat, order_id, name FROM tickets JOIN events ON events.id = event_id WHERE code = %s", (code,)
    )
    party = sql("SELECT holder, seat, code = %s FROM tickets WHERE order_id = %s", (code, order_id))
    want = {"ticket": code, "holder": holder, "seat": seat, "event": event}
    try:
        for field, value in want.items():
            if got[field] != value:
                raise Fail(f"{code}: {field} should be {value!r}, got {got[field]!r}.")
        answered = sorted((p["holder"], p["seat"], p["checked_in"]) for p in got["party"])
        if answered != sorted(party):
            raise Fail(f"{code}: the party does not match the other tickets in the order.")
        signature = got["pass"]
        admitted = got["admitted"]
    except (KeyError, TypeError):
        raise Fail(f"{code}: the answer is missing fields the scanners use.") from None
    numbers = sql("SELECT id FROM wallet_passes WHERE ticket_code = %s AND signature = %s", (code, signature))
    if not numbers:
        raise Fail(f"{code}: the pass in the answer is not recorded in wallet_passes.")
    if signature != hashlib.sha256(f"{code}:{numbers[0][0]}".encode()).hexdigest()[:20]:
        raise Fail(f"{code}: the pass was not signed by the vendor.")
    return admitted


def expect(code, want, what):
    status, got = scan(code)
    if status != want:
        raise Fail(f"{what} should get HTTP {want}, got {name(status)}.")
    return got


def check():
    if compare("A-0001", expect("A-0001", 200, "A first scan")) != 1:
        raise Fail("After the first scan of the evening, admitted should be 1.")
    expect("A-0001", 409, "A second scan of the same ticket")
    expect("Z-9999", 404, "A ticket that does not exist")

    # A busy door: thirty tickets from thirty different orders at the same moment.
    codes = friday(range(13, 193, 6))
    results = together(scan, codes, at_once=len(codes))
    statuses = [status for status, _ in results]
    if statuses != [200] * len(codes):
        raise Fail(f"{len(codes)} tickets scanned at the same moment, and not all got data: {summary(statuses)}.")
    for code, (_, got) in zip(codes, results):
        compare(code, got)

    # One ticket at ten doors at once admits one person.
    statuses = [status for status, _ in together(scan, ["A-0007"] * 10, at_once=10)]
    if sorted(statuses) != [200] + [409] * 9:
        raise Fail(f"Ten doors scanned A-0007 at once. Want one 200 and nine 409, got {summary(statuses)}.")


run(check)
PY
