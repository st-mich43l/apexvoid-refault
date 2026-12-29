FROM python:3.13.18-alpine3.25
RUN apk add --no-cache "openssl~=3.5" \
  && printf '#!/bin/sh\nexec sh /admin/ca.sh "$@"\n' > /usr/local/bin/ca \
  && chmod 755 /usr/local/bin/ca
COPY first-start.sh /first-start.sh
COPY harness.py /harness.py
