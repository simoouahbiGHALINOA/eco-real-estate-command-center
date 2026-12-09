# ECO Real Estate Command Center

A runnable property-operations dashboard for a multi-property rental portfolio. It brings property inventory, active leases, scheduled rent, and maintenance work orders into one validated Go service.

## Run locally

```powershell
go run ./cmd/demo
go run ./cmd/server
```

The demo prints a deterministic JSON portfolio summary. The HTTP service listens on `127.0.0.1:8080` by default; set `HTTP_ADDR` to change the bind address.

| Endpoint | Description |
| --- | --- |
| `GET /health` | Service health |
| `GET /api/dashboard` | Unit occupancy, scheduled rent, and maintenance KPIs |
| `GET /api/properties` | Property inventory, sorted by ID |
| `GET /api/leases` | Lease register and status |
| `GET /api/maintenance` | Work-order register |

## Verify

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

See [docs/architecture.md](docs/architecture.md) for domain rules and [the project site](https://simoouahbighalinoa.github.io/eco-real-estate-command-center/) for the overview.
