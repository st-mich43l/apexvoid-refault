FROM golang:1.27.5-alpine3.25 AS build
WORKDIR /src
COPY *.go ./
RUN go mod init gateway && CGO_ENABLED=0 go build -p 2 -o /gateway .

# Python is here for the lab's checks. The gateway does not use it.
FROM python:3.13.18-alpine3.25
COPY --from=build /gateway /usr/local/bin/gateway
COPY harness.py /harness/harness.py
ENV PYTHONPATH=/harness
COPY run.sh /run.sh
CMD ["sh", "/run.sh"]
