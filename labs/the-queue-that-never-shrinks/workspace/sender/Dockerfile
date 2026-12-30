# Python and the Kafka client. Only this build needs the internet.
FROM python:3.13.18-slim-trixie
RUN pip install --no-cache-dir --only-binary=:all: confluent-kafka==2.16.2
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
WORKDIR /app/sender
COPY . .
