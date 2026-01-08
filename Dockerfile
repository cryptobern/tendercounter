# Stage 1: Build binary in container with Go installed
FROM golang:1.25-alpine3.23 AS builder

RUN apk update && apk upgrade

COPY / /tendercounter
WORKDIR /tendercounter

RUN go build -o tendercounter

# Stage 2: Container to run application in. Using same Alpine version as we
# used to build it above.
FROM alpine:3.23

# We fix those so we they are known, making it easier to wrangle with file
# permissions on mounted directories.
ARG UID=1000
ARG GID=1000

LABEL maintainer="michael.senn@unibe.ch"

ENV ABCIHOME=/tendercounter

RUN apk update && \
    apk upgrade && \
    apk --no-cache add bash && \
    addgroup -g "$GID" tendercounter && \
    adduser -S -G tendercounter -u "$UID" tendercounter -h "$ABCIHOME"

# Anything from now on is run as the non-privileged application user
USER tendercounter
WORKDIR $ABCIHOME

COPY --from=builder /tendercounter/tendercounter /usr/bin/tendercounter
STOPSIGNAL SIGTERM

ENTRYPOINT ["/usr/bin/tendercounter"]
CMD ["-bind", "tcp://0.0.0.0:26658"]
