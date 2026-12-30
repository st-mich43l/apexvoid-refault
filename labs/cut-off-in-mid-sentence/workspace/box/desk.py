"""The dispatch desk's phone system: a SIPp scenario that answers every call."""

import pathlib
import re
import subprocess

t1 = int(re.search(r"^sip_t1_ms\s*=\s*(\d+)", pathlib.Path("/box/pbx.conf").read_text(), re.M).group(1))

# The waits, in milliseconds, between one sending of the answer and the next.
waits = [t1, 2 * t1, 4 * t1] + [8 * t1] * 7 + [t1]

OK = """  <send>
    <![CDATA[
SIP/2.0 200 OK
[last_Via:]
[last_From:]
[last_To:];tag=[pid]desk[call_number]
[last_Call-ID:]
[last_CSeq:]
[last_Record-Route:]
Contact: <sip:desk@[local_ip]:[local_port]>
Content-Length: 0

    ]]>
  </send>
"""

BYE = """  <send retrans="500">
    <![CDATA[
BYE [next_url] SIP/2.0
Via: SIP/2.0/[transport] [local_ip]:[local_port];branch=[branch]
[routes]
From: <sip:desk@[local_ip]:[local_port]>;tag=[pid]desk[call_number]
To: [$from]
Call-ID: [call_id]
CSeq: 1 BYE
Max-Forwards: 70
Content-Length: 0

    ]]>
  </send>
  <recv response="200" timeout="5000" ontimeout="done"/>
"""

answers = ""
for i, ms in enumerate(waits):
    on_timeout = "giveup" if i == len(waits) - 1 else f"again{i + 1}"
    label = f'  <label id="again{i}"/>\n' if i else ""
    answers += f'{label}{OK}  <recv request="ACK" timeout="{ms}" ontimeout="{on_timeout}" next="confirmed"/>\n'


def log(words):
    return f'<action><log message="[timestamp] [call_id] {words}"/></action>'


scenario = f"""<?xml version="1.0" encoding="ISO-8859-1" ?>
<scenario name="desk">
  <recv request="INVITE" rrs="true">
    <action>
      <ereg regexp=".*" search_in="hdr" header="From:" assign_to="from" check_it="true"/>
      <ereg regexp="sip:desk-short@" search_in="msg" assign_to="short"/>
      <log message="[timestamp] [call_id] answered"/>
    </action>
  </recv>
  <send>
    <![CDATA[
SIP/2.0 180 Ringing
[last_Via:]
[last_From:]
[last_To:];tag=[pid]desk[call_number]
[last_Call-ID:]
[last_CSeq:]
[last_Record-Route:]
Contact: <sip:desk@[local_ip]:[local_port]>
Content-Length: 0

    ]]>
  </send>
{answers}  <label id="confirmed"/>
  <nop>{log("acknowledged")}</nop>
  <nop next="short_call" test="short"/>
  <recv request="BYE" timeout="900000" ontimeout="done">
    {log("hung up by the caller")}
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
  <label id="short_call"/>
  <pause milliseconds="2000"/>
  <nop>{log("hung up by the desk")}</nop>
{BYE}  <nop next="done"/>
  <label id="giveup"/>
  <nop>{log("dropped by the desk")}</nop>
{BYE}  <label id="done"/>
</scenario>
"""

pathlib.Path("/tmp/desk.xml").write_text(scenario)
events = pathlib.Path("/state/desk.log")
events.touch()
# Show what happens to each call in `refault logs desk`.
subprocess.Popen(["sh", "-c", "tail -n 0 -F /state/desk.log | grep --line-buffered -v acknowledged | sed -u -E 's/^\\S+\\s+([0-9:]+)\\S*\\s+\\S+/\\1/'"])
raise SystemExit(subprocess.run(
    ["sipp", "-sf", "/tmp/desk.xml", "-p", "5060", "-l", "200", "-nostdin",
     "-trace_logs", "-log_file", str(events), "-log_overwrite", "false",
     "-trace_msg", "-message_file", "/traces/desk.log", "-message_overwrite", "false"],
    stdout=subprocess.DEVNULL,
).returncode)
