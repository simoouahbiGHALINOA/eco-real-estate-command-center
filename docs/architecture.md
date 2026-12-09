# Real Estate Command Center Architecture

The service is a small, dependency-free Go application with an in-memory portfolio fixture and a read-only HTTP API.

## Domain model and invariants

- **Properties** define rentable unit capacity.
- **Leases** belong to known properties; active leases represent occupied units and contribute to scheduled monthly rent. Lease IDs are unique, and active leases cannot exceed a property's unit count.
- **Maintenance work orders** belong to known properties and carry a validated priority and lifecycle status. Completed work is excluded from open-work KPIs.
- `Portfolio.Validate` checks cross-record references and domain invariants before `Dashboard` produces deterministic occupancy, rent, and maintenance measures.

## Request flow

`cmd/server` constructs the sample portfolio and serves the `internal/commandcenter` handler. `/api/dashboard`, `/api/properties`, `/api/leases`, and `/api/maintenance` expose read-only JSON; `/health` is suitable for local service checks. Invalid fixture data fails the dashboard request with a generic server error rather than leaking validation details.

The in-memory fixture keeps the project runnable without credentials or infrastructure. Replace it with a repository implementation when connecting persistent property-management data.
