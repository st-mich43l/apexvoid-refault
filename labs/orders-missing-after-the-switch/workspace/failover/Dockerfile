FROM python:3.13.18-slim-trixie
RUN pip install --no-cache-dir "psycopg[binary]==3.2.*"
COPY agent.py /failover/
CMD ["python", "-u", "/failover/agent.py"]
