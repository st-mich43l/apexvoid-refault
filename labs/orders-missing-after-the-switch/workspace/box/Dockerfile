# The link, the shop servers and the desk, where the customers and checks are.
FROM python:3.13.18-slim-trixie
RUN apt-get update && apt-get install -y --no-install-recommends postgresql-client && rm -rf /var/lib/apt/lists/*
RUN pip install --no-cache-dir "psycopg[binary]==3.2.*"
COPY box/ /box/
COPY repair/ /repair/
ENV PYTHONPATH=/box PYTHONDONTWRITEBYTECODE=1 PGUSER=postgres PGDATABASE=shop
