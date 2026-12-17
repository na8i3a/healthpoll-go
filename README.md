# healthpoll-go

`healthpoll` polls HTTP health endpoints from an INI file and prints a compact status table. It is intended for small fleets such as SQLite backup workers, where a quick terminal check is more useful than a full metrics stack.

## Quick start

Build the binary and point it at a config file:

```sh
go build -o healthpoll .
./healthpoll endpoints.ini --interval 5s
```

A single cycle looks like this:

```text
NAME             STATUS  CODE  LATENCY  DETAIL
backup-primary   UP      200   12ms     -
backup-replica   UP      200   18ms     -
wal-archive      DOWN    503   7ms      Service Unavailable
```

Use `--once` when you only need one table, for example in a cron job or a pre-deploy check:

```sh
./healthpoll endpoints.ini --once
```

## Endpoints file

The file is a small INI format. Each section is one endpoint. `url` is required; `timeout` defaults to `3s`.

```ini
[backup-primary]
url = http://127.0.0.1:8081/health
timeout = 2s

[wal-archive]
url = http://127.0.0.1:8082/health
```

Blank lines and lines starting with `#` or `;` are ignored. Duplicate section names, unknown keys, missing URLs, and non-HTTP URLs are rejected with a line number.

## How it works

- The parser reads the file with `bufio.Scanner` and validates each section before polling starts.
- Every endpoint is polled concurrently, while the output keeps the order from the config file.
- A response in the 200-299 range is shown as `UP`; any other response or transport error is shown as `DOWN`.
- Response bodies are read up to 4 KiB and discarded, so a chatty health endpoint cannot flood the terminal.
- The process repeats every `--interval` until interrupted.

## Flags

| Flag | Default | Purpose |
| --- | --- | --- |
| `--interval` | `5s` | Delay between poll cycles |
| `--once` | `false` | Run one cycle and exit |

## Project layout

```text
main.go          flag parsing and poll loop
config.go        INI scanner and validation
poller.go        HTTP checks, concurrent polling, table output
*_test.go        parser and output tests
```

## Development and tests

```sh
go test ./...
go vet ./...
```

The project uses only the Go standard library and has no runtime dependencies.

## Limitations

`healthpoll` checks HTTP status only. It does not inspect JSON payloads, retry failed requests, or export metrics. For long-running supervision, run it under a process manager and ship the table elsewhere if you need history.

## License

MIT. See `LICENSE`.
