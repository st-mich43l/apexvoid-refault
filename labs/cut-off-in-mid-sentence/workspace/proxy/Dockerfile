FROM debian:trixie-slim
RUN apt-get update && apt-get install -y --no-install-recommends "kamailio=6.0.*" && rm -rf /var/lib/apt/lists/*
COPY kamailio.cfg /etc/kamailio/kamailio.cfg
# The log goes to `refault logs proxy` and to /traces/proxy.log.
CMD ["bash", "-c", "exec > >(tee -a /traces/proxy.log) 2>&1; exec kamailio -DD -E -f /etc/kamailio/kamailio.cfg"]
