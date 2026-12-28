FROM python:3.13-alpine
WORKDIR /load
RUN pip install --no-cache-dir psycopg==3.3.11 psycopg-binary==3.3.11 typing_extensions==4.16.0
COPY . .
CMD ["python", "-u", "doors.py"]
