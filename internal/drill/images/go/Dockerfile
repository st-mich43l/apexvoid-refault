# The image of a Go drill. Building it is the only time anything is downloaded:
# a check runs without a network. The standard library is compiled here, with
# the race detector, so that a check compiles only the drill.
FROM golang:1.27.5-alpine3.25@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa
RUN apk add --no-cache gcc~=15.2 musl-dev~=1.2
ENV GOCACHE=/opt/gocache GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=1
RUN go build -race std \
 && mkdir /tmp/warm && cd /tmp/warm && go mod init warm \
 && printf 'package warm\nimport ("testing"; "testing/synctest")\nfunc TestWarm(t *testing.T) { synctest.Test(t, func(*testing.T) {}) }\n' > warm_test.go \
 && go test -race -count=1 . && rm -rf /tmp/warm
COPY check.sh /opt/refault/
ENTRYPOINT ["/bin/sh", "/opt/refault/check.sh"]
