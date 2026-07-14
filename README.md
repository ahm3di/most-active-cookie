# Most Active Cookie

A command-line tool that processes a cookie log file and returns the most active cookie(s) for a specified day. The most active cookie is the one seen the most times during the given day. If multiple cookies tie, all are returned on separate lines.

## Prerequisites

- **Go** 1.26 or later

## Installation

```bash
go build -o most-active-cookie ./cmd/
```

## Usage

```
./most-active-cookie -f <file> -d <date>
```

| Flag | Description |
|---|---|
| `-f` | Path to the cookie log CSV file (required) |
| `-d` | Date to query in `YYYY-MM-DD` format, UTC (required) |
| `-h` | Show help |

## Assumptions

- The `-d` date is in UTC timezone.
- Cookies in the log are sorted by timestamp in **descending** order (most recent first).
- Enough memory is available to store the entire file.

## Development

```bash
# Run CLI
go run ./cmd/ -f cookie_log.csv -d 2018-12-09

# Run all tests
go test ./... -v

# Build
go build -o most-active-cookie ./cmd/

# Clean build artifacts
go clean
rm -f most-active-cookie most-active-cookie.exe
```

## Examples

Given this log (`cookie_log.csv`):

```
cookie,timestamp
AtY0laUfhglK3lC7,2018-12-09T14:19:00+00:00
SAZuXPGUrfbcn5UA,2018-12-09T10:13:00+00:00
5UAVanZf6UtGyKVS,2018-12-09T07:25:00+00:00
AtY0laUfhglK3lC7,2018-12-09T06:19:00+00:00
SAZuXPGUrfbcn5UA,2018-12-08T22:03:00+00:00
4sMM2LxV07bPJzwf,2018-12-08T21:30:00+00:00
fbcn5UAVanZf6UtG,2018-12-08T09:30:00+00:00
4sMM2LxV07bPJzwf,2018-12-07T23:30:00+00:00
```

### Single most active cookie

```bash
$ ./most-active-cookie -f cookie_log.csv -d 2018-12-09
AtY0laUfhglK3lC7
```

### Multiple most active cookies

```bash
$ ./most-active-cookie -f cookie_log.csv -d 2018-12-08
SAZuXPGUrfbcn5UA
4sMM2LxV07bPJzwf
fbcn5UAVanZf6UtG
```

### No entries on date

```bash
$ ./most-active-cookie -f cookie_log.csv -d 2018-12-10
```
