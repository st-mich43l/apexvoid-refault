# The desk: your shell, the people using the apps, and the checks.
FROM python:3.13.18-slim-trixie
RUN pip install --no-cache-dir "pyjwt[crypto]==2.10.1"
COPY box/ /box/
COPY jobs/ /jobs/
RUN chmod +x /box/visit.py && ln -s /box/visit.py /usr/local/bin/visit
ENV PYTHONPATH=/box PYTHONDONTWRITEBYTECODE=1
