# ADR 0013 — Track-declared Collection membership lookup

## Context

Collection needs Track data to admit and list its members, and Track responses need to report each Track's Collection. Cover fallback for Tracks without their own cover will need the same lookup wherever a Track is presented, including Playlist views. The architecture check rejects a cycle between `collection` and `track`, so only one of the two modules can import the other's `api` package.

## Decision

`collection` depends on `track/api`, as Playlist and Playback do. `track` never imports `collection`.

Track declares the read-only `CollectionMemberships` contract in `track/api`, and the Collection service implements it. Bootstrap builds the Track service, builds the Collection service with it, and then attaches that service to Track with `WithCollections`. A Track service without the lookup reports no memberships.

This is a narrow exception to the provider-owned contracts in [ADR 0004](./0004-module-api-contracts.md). It applies only to a read-only lookup that a core module needs from a module that already depends on it. Other cross-module calls keep provider-owned contracts.

## Consequences

- Collection keeps its membership rules, storage, and HTTP API in one module.
- `track/service` resolves membership in one place, `Views`, with one lookup per batch. Data derived from membership, such as a fallback cover, belongs there, and each Track representation reads it from that result.
- The lookup implementation reads only Collection storage. Calling a Track read that resolves membership would recurse.
- Track knows a small, fixed shape of Collection data. The Track service is wired in two steps.

## Alternatives considered

- **Orchestration module.** Track could import `collection/api` while a third module depends on both and serves the Collection HTTP API. That keeps every contract provider-owned, but it makes the core Track module depend on an optional grouping, and it splits admission, ordering, and sorting between two modules joined by a wide `collection/api`.
- **Composition above Track.** A separate module could add Collection data to Track responses. Every handler that returns a Track, including Playlist detail, would have to move there or be wrapped.
