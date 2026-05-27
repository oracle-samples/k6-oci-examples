# ocisigner

This example shows how to build a k6 extension that signs OCI HTTP requests with the OCI Go SDK.

## Main Points

- [`ocisigner.go`](ocisigner.go): registers `k6/x/ocisigner` and exposes Go helpers to JavaScript
- [`usage_example.js`](usage_example.js): signs the request during each test iteration
- [`usage_setup_example.js`](usage_setup_example.js): signs once in `setup()` and reuses the headers during execution
- supports user, instance, and resource principal signing
- includes `opc-request-id` generation

## Security Note

This sample keeps request handling intentionally compact and assumes the caller
has already validated runtime inputs such as `TARGET_URL`, `TARGET_METHOD`,
`AUTH_MODE`, and `REQUEST_BODY`.

Before reusing this pattern in production, validate destination URLs, enforce
allowed HTTP methods and auth modes, and validate the request payload against
your expected schema.

## Build

From this directory:

```bash
xk6 build --with github.com/example/k6-examples/ocisigner=.
```

## Run

```bash
./k6 run usage_example.js
```

Or:

```bash
./k6 run usage_setup_example.js
```

Environment variables:

- `TARGET_URL`: required request URL
- `AUTH_MODE`: `USER_PRINCIPAL`, `INSTANCE_PRINCIPAL`, or `RESOURCE_PRINCIPAL`
- `TARGET_METHOD`: optional, defaults to `GET`
- `REQUEST_BODY`: optional JSON payload

`userPrincipalSignHeaders()` uses the standard OCI config provider.
The other signing methods rely on the matching OCI runtime environment.
