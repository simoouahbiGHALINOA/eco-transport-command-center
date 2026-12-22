# Transport operations architecture

The command center is a standard-library-only Go domain package. `NewCenter` validates a route and fleet inventory and owns the in-memory operational state. Callers change that state through explicit assignment and incident methods, then query a derived capacity snapshot.

## Domain model

| Entity | Operational meaning |
| --- | --- |
| `Route` | Named service with an active/suspended state and trips scheduled per day. |
| `Vehicle` | Fleet asset with passenger capacity and ready/maintenance status. |
| `Incident` | Route-linked operational issue with severity and open/resolved lifecycle. |
| `CapacityReport` | Deterministic fleet and per-route view of daily passenger capacity. |

`AssignVehicle` accepts only ready vehicles and active routes. One vehicle can serve at most one route at a time. Inventory construction rejects duplicate identifiers, invalid capacities/schedules, unknown assigned vehicles, and assignments to maintenance vehicles.

## Capacity and safety rules

For each active, non-blocked route:

```text
seats per day = sum(assigned vehicle passenger capacity) × trips per day
```

Suspended routes contribute zero scheduled seats. An open critical incident on a route marks that route blocked for capacity reporting without silently changing its configured route status. Resolving the incident restores the route's planned capacity if the route itself remains active. Open non-critical incidents remain visible but do not automatically remove capacity.

## Extension points

The package has no database, network listener, or external service dependency. A production adapter can persist the same typed entities, enforce authorization around mutations, and publish changes to dispatch dashboards. The capacity report is derived at query time so the core remains easy to test and replay.

## Verification

Focused tests cover vehicle assignment guards, daily seat calculations, critical-incident capacity suppression and recovery, and duplicate assignment rejection.
