#!/usr/bin/env python3
"""Ring the dispatch desk as a customer of one phone company.

    call farrowline            ring, stay on the line for a minute, hang up
    call elmtel --seconds 10

The messages the customer's phone sends and receives are added to
/traces/<company>.log.
"""

import argparse
import pathlib
import secrets
import socket
import subprocess
import tempfile
import time

COMPANIES = ("elmtel", "farrowline")

MESSAGE = """  <send{retrans}>
    <![CDATA[
{method} {target} SIP/2.0
Via: SIP/2.0/[transport] [local_ip]:[local_port];branch=[branch]
{routes}From: <sip:customer@[local_ip]:[local_port]>;tag=[pid]customer[call_number]
{to}
Call-ID: [call_id]
CSeq: {cseq} {method}
Contact: <sip:customer@[local_ip]:[local_port]>
Max-Forwards: 70
Content-Length: 0

    ]]>
  </send>
"""


def log(words):
    return f'<action><log message="{words}"/></action>'


def scenario(seconds, silent):
    invite = MESSAGE.format(retrans=' retrans="500"', method="INVITE", target="sip:[service]@[remote_ip]:[remote_port]",
                            routes="", to="To: <sip:[service]@[remote_ip]:[remote_port]>", cseq=1)
    inside = dict(target="[next_url]", routes="[routes]\n", to="[last_To:]")
    ended = f"""  <recv request="BYE" timeout="{seconds * 1000}" ontimeout="hangup">
    {log("ended-by-desk")}
  </recv>
  <send next="done">
    <![CDATA[
SIP/2.0 200 OK
[last_Via:]
[last_From:]
[last_To:]
[last_Call-ID:]
[last_CSeq:]
Content-Length: 0

    ]]>
  </send>
"""
    body = f"""{invite}  <recv response="100" optional="true"/>
  <recv response="180" optional="true"/>
  <recv response="200" rrs="true" timeout="8000">
    <action>
      <log message="answered"/>
      <assignstr assign_to="port" value="5060"/>
      <ereg regexp=".*&lt;(sip:[^&gt;]*)&gt;" search_in="hdr" header="Record-Route:" assign_to="line,uri" check_it="true"/>
      <ereg regexp="sip:([A-Za-z0-9.-]+)" search_in="var" variable="uri" assign_to="named,host" check_it="true"/>
      <ereg regexp="sip:[A-Za-z0-9.-]+:([0-9]+)" search_in="var" variable="uri" assign_to="with,port"/>
    </action>
  </recv>
  <Reference variables="line,named,with"/>
"""
    if silent:  # used by the checks: a phone that answers nothing back
        body += '  <Reference variables="host,port"/>\n' + ended.replace('ontimeout="hangup"', 'ontimeout="done"')
    else:
        body += """  <nop>
    <action><setdest host="[$host]" port="[$port]" protocol="udp"/></action>
  </nop>
""" + MESSAGE.format(retrans="", method="ACK", cseq=1, **inside) + ended + f"""  <label id="hangup"/>
{MESSAGE.format(retrans=' retrans="500"', method="BYE", cseq=2, **inside)}  <recv response="200" timeout="4000" ontimeout="unheard">
    {log("hung-up")}
  </recv>
  <nop next="done"/>
  <label id="unheard"/>
  <nop>{log("unheard")}</nop>
"""
    return f'<?xml version="1.0" encoding="ISO-8859-1" ?>\n<scenario name="customer">\n{body}  <label id="done"/>\n</scenario>\n'


def call(company, seconds=60, service="desk", silent=False):
    """Returns the Call-ID, what happened, and after how many seconds."""
    proxy = f"sip-{company}.kestrel.example"
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as s:
        s.connect((proxy, 5060))
        address = s.getsockname()[0]
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as s:
        s.bind((address, 0))
        port = s.getsockname()[1]
    name = f"{company}-{secrets.token_hex(3)}"
    with tempfile.TemporaryDirectory() as tmp:
        xml, events = pathlib.Path(tmp, "customer.xml"), pathlib.Path(tmp, "events.log")
        xml.write_text(scenario(seconds, silent))
        start = time.monotonic()
        try:
            subprocess.run(
                ["sipp", f"{proxy}:5060", "-sf", str(xml), "-s", service, "-m", "1", "-t", "u1", "-i", address, "-p", str(port),
                 "-cid_str", f"{name}@%s", "-nostdin", "-trace_logs", "-log_file", str(events),
                 "-trace_msg", "-message_file", f"/traces/{company}.log", "-message_overwrite", "false"],
                cwd=tmp, capture_output=True, timeout=seconds + 30,
            )
        except subprocess.TimeoutExpired:
            pass
        took = time.monotonic() - start
        seen = events.read_text().split() if events.exists() else []
    for outcome in ("ended-by-desk", "hung-up", "unheard"):
        if outcome in seen:
            break
    else:
        outcome = "lost" if "answered" in seen else "unanswered"
    if outcome == "unheard":
        took -= 4  # the time spent waiting for a reply to the hang-up
    return f"{name}@{address}", outcome, took


WORDS = {
    "ended-by-desk": "The desk ended the call after {0} s.",
    "hung-up": "You hung up after {0} s.",
    "unheard": "You hung up after {0} s, and nothing answered.",
    "lost": "The call was answered, then failed.",
    "unanswered": "Nobody answered the call.",
}


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("company", choices=COMPANIES)
    parser.add_argument("--seconds", type=int, default=60, help="how long to stay on the line")
    args = parser.parse_args()
    print(f"Ringing through {args.company}. You will hang up after {args.seconds} s.", flush=True)
    call_id, outcome, took = call(args.company, args.seconds)
    print(WORDS[outcome].format(round(took)))
    print(f"Call-ID: {call_id}")


if __name__ == "__main__":
    main()
