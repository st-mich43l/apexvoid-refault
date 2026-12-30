# The desk's phone system, the customers' phones and the bench, all made with SIPp.
FROM debian:trixie-slim
RUN apt-get update && apt-get install -y --no-install-recommends "sip-tester=1:3.7.*" python3 less && rm -rf /var/lib/apt/lists/*
COPY box/ /box/
COPY desk/pbx.conf /box/pbx.conf
RUN ln -s /box/call.py /usr/local/bin/call && chmod +x /box/call.py
WORKDIR /traces
