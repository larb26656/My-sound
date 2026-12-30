# Domain pattern

## Design principles

1. The aggregate root owns its state and enforces the rules for changing it.
2. Validate required inputs in the factory and initialize the aggregate in a valid state.
3. Expose methods named for business actions, such as confirming a track upload. Keep entity fields private, including identity and timestamps. Expose read accessors and business methods; use explicit restore functions for persisted state and copy mutable values at boundaries.
4. Return typed `apperr` errors for business failures. See the [application error pattern](./errors.md) for shared definitions, module-specific codes, and structured details.

## Example aggregate

See the [Track aggregate](../../backend/internal/modules/library/track/domain/track.go) for state, validation, and transitions.

## Domain checklist

- [ ] Express invariants in domain methods so their rules can be read directly from the Go code.
- [ ] Define status constants and check the current state before applying a transition.
- [ ] Store historical snapshots in the aggregate that owns the record when the workflow requires them.
- [ ] Cover successful behavior and rejected transitions in `domain/*_test.go`.

## Layer boundaries

Keep transactions and repository calls in the layers that coordinate persistence. Map HTTP DTOs and database rows in their adapters. Add event publishing when a concrete workflow requires it.
