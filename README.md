# Tendercounter

Tendercounter is a basic distributed application running atop the CometBFT
statemachine replication protocol ('ABCI app' in CometBFT terminology),
implementing a counter.

To interact with it, send a transaction containing a binary payload whose first
9 bytes are equal to the ASCII encoding of `increment`. Any additional bytes
are ignored, and can be e.g. filled with random  bytes to be able to send
multiple requests, or have payloads of a certain size.

Invoking CometBFT's `query` method will return the current (finalized) version
of the counter.

## How to use

Build the application:
```
go build 
```

Then, run the ABCI app, telling it to which address to bind. Can be either
`tcp://` for TCP, or `unix://` for a unix socket. If `-bind` is left out, it
defaults to `tcp://127.0.0.1:26658`.
```
./tendercounter -bind tcp://127.0.0.1:20000
```

Then, start CometBFT, pointing it to your ABCI app:
```
cometbft node --proxy_app=tcp://127.0.0.1:20000
```

For instructions on how to initialize a CometBFT deployment, check their
documentation.

## Docker deployment

This app is automatically built and packaged into a Docker container by Gitlab
CI, from which you can pull the container. Alternatively you can build it
yourself via standard means.

When running in Docker, be sure to bind the ABCI app to an interface allowing
it to be reached from outside the container. This is most easily done by
binding it to `0.0.0.0`.

By default, the ABCI app in Docker will bind to `tcp://0.0.0.0:26658`. You can
overwrite this by passing CLI flags to `tendercounter` as the Docker command.

## Artifact evalution

For artifact evaluation of CCS 2026, we recommend to build the application as a
Docker container, and publish to a repository of your choice:
```
docker build -t CHANGEME/tendercounter:ccs26 .
docker push CHANGEME/tendercounter:ccs26
```

For convenience, we provide a built container in a [public Dockerhub repository](https://hub.docker.com/r/cryptobern/tendercounter):
- `cryptobern/tendercounter:ccs26`
