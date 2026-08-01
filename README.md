# healthpoll

Small Go poller for HTTP health endpoints. Reads a list of name/url pairs,
probes them concurrently on an interval, and prints one status row per
endpoint.

## Quick start

    go build -o healthpoll .
    ./healthpoll endpoints.ini --interval 5s

Sample config:

    # endpoints.ini
    api = http://127.0.0.1:8080/health
    web = http://127.0.0.1:9090/healthz
    metrics = http://127.0.0.1:9100/-/healthy

First round looks like this:

    ENDPOINT  STATUS  LATENCY  DETAIL
    api       200 ok  4ms      -
    web       503     2ms      -
    metrics   200 ok  11ms     -
    2 ok, 1 failing

Ctrl-C ends the loop cleanly. Add `--once` to run a single round and exit 1
when anything is failing, which is handy as a deploy gate.

## Flags

| flag | default | meaning |
| --- | --- | --- |
| `--interval` | `5s` | pause between rounds |
| `--timeout` | `3s` | per-request deadline |
| `--once` | `false` | one round, then exit |

The config path is the only positional argument. Anything else is rejected
before the first request.

## Config format

One `name = url` pair per line. Blank lines and lines starting with `#` are
skipped. Only `http://` and `https://` are accepted. A missing separator, an
empty name or url, or an unknown scheme aborts the load, so typos fail fast
instead of turning into mystery 0 ms failures.

## Status rules

2xx and 3xx count as healthy. Everything else, plus transport errors and
timeouts, lands in the failing bucket. Latency is wall time for the request
including connection setup, rounded to the millisecond.

## Layout

    main.go        flag parsing, loop, signal handling
    config.go      endpoints.ini reader
    poll.go        concurrent prober and table formatter
    *_test.go      parser and prober tests

## Development

    gofmt -l .
    go vet ./...
    go test ./...

Tests spin up `httptest` servers, so they need no network access. The prober
caps itself at eight in-flight requests; that number lives in `NewPoller`.
