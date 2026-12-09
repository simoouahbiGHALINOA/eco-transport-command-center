# ECO Transport Command Center

An offline Go operations core for coordinating passenger routes, vehicle assignments, service incidents, and daily seat capacity.

## What it does

- Validates route schedules, fleet readiness, and vehicle assignments.
- Prevents unavailable vehicles from being assigned or double-booked.
- Tracks route-linked incidents and resolves them explicitly.
- Removes planned capacity from suspended routes and routes with open critical incidents.
- Reports fleet readiness, unassigned vehicles, and seats scheduled per day.

The package uses only the Go standard library and keeps its state in memory. It is intended as a deterministic domain layer that can be embedded behind an API, dispatcher console, or event adapter.

## Run the demo

```powershell
go run ./cmd/demo
```

The demo prints a JSON capacity snapshot for two routes and a sample road incident.

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Project layout

- `internal/commandcenter`: route, fleet, incident, and capacity domain logic.
- `cmd/demo`: runnable sample operations scenario.
- `docs/architecture.md`: domain invariants and capacity rules.
- `docs/index.html`: project overview published through GitHub Pages.

See [the architecture guide](docs/architecture.md) for the domain contract.
