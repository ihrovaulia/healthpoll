# healthpoll

Poll HTTP health endpoints from an INI file and print a compact table. It is a
single static binary with no runtime dependencies beyond the Go standard library.

## Quick start

```sh
go install github.com/ihrovaulia/healthpoll@latest
healthpoll endpoints.ini --interval 5s
```

The first poll runs immediately. Use `--once` for cron jobs and scripts.

```text
NAME   STATUS  CODE  LATENCY  ERROR
api    ok      200   18ms     -
web    fail    503   41ms     got 503 want 200
```

## Endpoint file

Endpoints are grouped by section name. Only `url` is required; `method`
defaults to `GET` and `expect` defaults to `200`.

```ini
[api]
url = https://api.internal/health
expect = 200

[web]
url = http://web.internal/ready
method = HEAD
expect = 204
```

Unknown keys and duplicate sections are rejected so typos fail fast.

## Flags

| Flag | Default | Purpose |
| --- | --- | --- |
| `--interval` | `5s` | Delay between poll rounds |
| `--timeout` | `2s` | Per-request timeout |
| `--once` | `false` | Run one round and exit |
| `--json` | `false` | Print a JSON array instead of a table |

Exit status is `0` when every endpoint matches its expected code and `1` when
any endpoint fails. Configuration and flag errors exit with `2`.

## Output

The table keeps endpoint order from the INI file. `--json` emits fields named
`name`, `ok`, `status`, `latency_ms`, and an optional `error`.

```sh
healthpoll endpoints.ini --once --json
```

## How it works

Each round starts one goroutine per endpoint, waits for all requests, then
renders the results. Response bodies are drained up to 4 KiB so connections can
be reused, but body content is never printed.

## Development

```sh
go test ./...
go vet ./...
```

## Limits

The poller keeps no history, sends no retries, and does not evaluate response
bodies. It is intended for small service lists and quick operational checks.
