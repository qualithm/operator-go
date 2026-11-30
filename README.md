# Operator

[![CI](https://github.com/qualithm/operator-go/actions/workflows/ci.yaml/badge.svg)](https://github.com/qualithm/operator-go/actions/workflows/ci.yaml)
[![codecov](https://codecov.io/gh/qualithm/operator-go/graph/badge.svg)](https://codecov.io/gh/qualithm/operator-go)
[![Go Reference](https://pkg.go.dev/badge/github.com/qualithm/operator-go.svg)](https://pkg.go.dev/github.com/qualithm/operator-go)

Go client library and operator CLI for the Qualithm platform management API. The shared `operator`
package authenticates with a member API token and backs both the `qualithm` CLI and the
[`operator-mcp`](https://github.com/qualithm/operator-mcp) server, so the two surfaces never
diverge.

## Features

- **`operator` client package** — typed methods over the management API, from device provisioning to
  teams, dashboards, automations, billing and observability.
- **`qualithm` CLI** — verbs over every resource, plus an idempotent `apply` for device-as-code
  manifests.
- **Dual output** — human-readable tables by default, stable JSON with `--json`.
- **Client-level dry-run** — `--dry-run` reports the planned mutation without sending it; GETs still
  execute so reads stay accurate.
- **Stable exit codes** — scriptable status mapping (auth, not-found, conflict, rate-limited,
  unavailable…).

## Installation

```bash
go install github.com/qualithm/operator-go/cmd/qualithm@latest
```

Use the client library directly:

```bash
go get github.com/qualithm/operator-go
```

## Quick Start

The CLI authenticates with a member API token (prefix `qm_tok_`). Provide it via `--token` or the
`QUALITHM_API_TOKEN` environment variable; point at an environment with `--url` or
`QUALITHM_API_URL` (defaults to `https://api.qualithm.com`).

```bash
export QUALITHM_API_TOKEN=qm_tok_...

# list devices as a table
qualithm device list

# create a time-boxed enrollment code for a scope
qualithm enrollment create --scope scp_defraa_123 --label lab-floor-2

# mint a device credential, machine-readable
qualithm credential mint --device dvc_defraa_123 --json

# preview a revoke without applying it
qualithm credential revoke --device dvc_defraa_123 --credential crd_defraa_123 --dry-run
```

Every verb accepts the global flags, before or after its positional arguments:

| Flag        | Env                  | Description                                |
| ----------- | -------------------- | ------------------------------------------ |
| `--url`     | `QUALITHM_API_URL`   | management API base URL                    |
| `--token`   | `QUALITHM_API_TOKEN` | member API token (`qm_tok_…`)                 |
| `--team`    | `QUALITHM_TEAM`      | team to act on (defaults to the token's)   |
| `--json`    | —                    | emit JSON instead of a human table         |
| `--dry-run` | —                    | report the planned change without applying |

## Usage

### Resources and verbs

| Resource     | Verbs                                                          |
| ------------ | -------------------------------------------------------------- |
| `authority`  | `list` · `create` · `revoke <id>`                              |
| `enrollment` | `list` · `create` · `revoke <id>`                              |
| `credential` | `list` · `mint` · `cert` · `rotate` · `revoke`                 |
| `device`     | `list` · `get <id>` · `create` · `update <id>` · `delete <id>` |
| `scope`      | `list` · `get <id>` · `create` · `update <id>` · `delete <id>` |
| `token`      | `list` · `create` · `revoke <id>`                              |
| `apply`      | `<manifest.yaml>` — idempotent device-as-code reconcile        |
| `version`    | print the CLI version                                          |

### Command examples

```bash
# devices
qualithm device list --scope scp_defraa_123 --json
qualithm device get dvc_defraa_123
qualithm device create --scope scp_defraa_123
qualithm device update dvc_defraa_123 --name gateway-01

# scopes: top-level in a zone, or nested under a parent
qualithm scope create --name factory --zone de-fra-a
qualithm scope create --name line-1 --parent scp_defraa_123

# credentials (one-time secrets are printed once, on create)
qualithm credential mint --device dvc_defraa_123 --label rotate-2027 --expires-at 2027-12-31T00:00:00Z
qualithm credential cert --device dvc_defraa_123 --csr-file device.csr --expires-days 90
qualithm credential rotate --device dvc_defraa_123 --credential crd_defraa_123 --revoke

# api tokens (create them in the app; the CLI lists and revokes)
qualithm token list

# certificate authorities (bring-your-own PEM)
qualithm authority create --name fleet-ca --kind byo --cert-file ca.pem
```

### device-as-code with `apply`

`apply` reconciles a fleet manifest, creating any missing devices (matched by name within a scope)
and leaving existing ones untouched. Combine with `--dry-run` to preview.

```yaml
# fleet.yaml
scopes:
  - id: scp_defraa_123
    devices:
      - name: gateway-01
      - name: gateway-02
```

```bash
qualithm apply fleet.yaml --dry-run   # show would-create / exists decisions
qualithm apply fleet.yaml             # apply
```

### Exit codes

| Code | Meaning                |
| ---- | ---------------------- |
| 0    | ok (including dry-run) |
| 1    | error                  |
| 2    | usage                  |
| 3    | auth (401 / 403)       |
| 4    | not found (404)        |
| 5    | conflict (409)         |
| 6    | rate limited (429)     |
| 7    | api (other non-2xx)    |
| 8    | unavailable (503)      |

403 is not always a missing permission — a paused zone also returns it:
`qualithm scope create --name <n> --zone <x>` returns exit code 3 with
`zone is not open for new scopes in this environment` while the zone is paused. Pick an open zone:
`Client.ListZones` reports which zones the environment has open.

### Using the client library

```go
package main

import (
	"context"
	"fmt"
	"log"

	operator "github.com/qualithm/operator-go"
)

func main() {
	client, err := operator.New("qm_tok_...")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	devices := func(ctx context.Context, cursor string) (operator.Page[operator.Device], error) {
		return client.ListDevices(ctx, cursor, operator.WalkLimit)
	}
	for d, err := range operator.All(ctx, devices) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(d.ID, d.Name)
	}
}
```

Every `List` method takes a cursor: empty for the first page, then the previous page's `NextCursor`.
`operator.All` walks a list to its end.

Enable a dry-run at construction so mutating calls return a `*operator.DryRunError` instead of
sending:

```go
client, _ := operator.New("qm_tok_...", operator.WithDryRun(true))
```

## API Reference

Full API documentation is hosted on
[pkg.go.dev](https://pkg.go.dev/github.com/qualithm/operator-go).

Serve docs locally:

```bash
make docs
```

## Examples

See the [`examples/`](examples/) directory for runnable examples:

| Example                                       | Description                          |
| --------------------------------------------- | ------------------------------------ |
| [`basic_usage`](examples/basic_usage/main.go) | Construct a client and list devices. |

```bash
go run ./examples/basic_usage
```

## Development

### Prerequisites

- [Go](https://go.dev/dl/) 1.26+

### Setup

```bash
make install-tools
```

This installs `golangci-lint`, `goimports`, `govulncheck` and `gosec` into `$GOPATH/bin` (`~/go/bin`
by default). Put that directory on your `PATH`.

### Building

```bash
make build
```

### Testing

```bash
make test              # unit tests with race detector
make test-coverage     # with coverage report
```

### Linting & Formatting

```bash
make lint
make fmt
make vet
```

### Security Tooling

```bash
make audit   # govulncheck
make gosec   # standalone gosec scan
make lint    # golangci-lint (includes gosec checks via .golangci.yaml)
```

`.github/workflows/audit.yaml` runs `govulncheck` and `gosec` daily.

## Minimum Supported Go Version

Go 1.26+.

## License

Apache-2.0
