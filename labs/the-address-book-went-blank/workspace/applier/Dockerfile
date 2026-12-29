FROM golang:1.27.5-alpine3.25 AS build
WORKDIR /src
COPY *.go ./
RUN go mod init applier && CGO_ENABLED=0 go build -p 2 -o /applier .

# Python is here for the lab's checks. The program does not use it.
FROM python:3.13.18-alpine3.25
COPY --from=build /applier /usr/local/bin/applier
COPY harness.py /harness/harness.py
ENV PYTHONPATH=/harness
CMD ["/usr/local/bin/applier"]
