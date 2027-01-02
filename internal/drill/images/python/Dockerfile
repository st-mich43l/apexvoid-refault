# The image of a Python drill. Building it is the only time anything is
# downloaded: a check runs without a network.
FROM python:3.13.18-alpine3.25@sha256:2dafa4c95926379dcc636436837cce19e084c7c42cf65f141e011529febca06e
COPY requirements.txt /opt/refault/
RUN pip install --no-cache-dir --require-hashes --no-deps -r /opt/refault/requirements.txt
COPY check.sh build.py refault_report.py /opt/refault/
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
ENTRYPOINT ["/bin/sh", "/opt/refault/check.sh"]
