FROM python:3.13.18-slim-trixie
RUN pip install --no-cache-dir "pyjwt[crypto]==2.10.1"
COPY signin/ /app/
COPY box/morning.py /app/
CMD ["python", "-u", "/app/server.py"]
