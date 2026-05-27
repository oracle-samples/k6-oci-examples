# unixsock

This example shows how to build a k6 output extension that batches metric samples and sends them as JSON over a Unix domain socket.

## Main Points

- [`unixsock.go`](unixsock.go): registers the `unixsock` output extension and implements buffering plus periodic flushing
- [`usage_example.js`](usage_example.js): a small k6 script that generates metrics for the output to ship
- one JSON array is written per flush interval
- the socket listener is intentionally out of scope; any process that listens on the configured Unix socket can consume the JSON batches

## Security Note

This sample keeps configuration handling intentionally compact and assumes the
caller has already validated runtime inputs such as `TARGET_URL` and the Unix
socket path passed through `--out unixsock=...`.

Before reusing this pattern in production, validate request destinations,
restrict the set of socket paths that may be used, and ensure the local socket
consumer enforces the access controls your deployment requires.

## Build

From this directory:

```bash
xk6 build --with github.com/example/k6-examples/unixsock=.
```

## Run

Start a Unix socket listener first, then run:

```bash
./k6 run --out unixsock=/tmp/k6.sock usage_example.js
```

Environment variables:

- `TARGET_URL`: optional request URL, defaults to `https://test.k6.io`
