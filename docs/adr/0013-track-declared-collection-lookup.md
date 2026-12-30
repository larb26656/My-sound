# ADR 0013 — Library-owned Track and Collection views

## Status

Accepted. This decision supersedes the earlier Track-declared Collection membership lookup.

## Context

Track responses need to report each Track's Collection, and cover fallback for Tracks without their own cover needs the same lookup wherever a Track is presented, including Playlist views. Collection also needs Track data to admit and list its members. Those capabilities used to sit in separate Track and Collection modules, which forced a cycle-avoiding lookup contract and two-stage wiring.

## Decision

Track and Collection live inside the Library Module as distinct internal areas. Library owns the public contracts that Playlist and Playback consume. Combined Track views read Collection membership with a SQLite JOIN inside Library, so a Track without a Collection still appears in the result.

Collection admission, exclusive membership, moves, removal, deletion, ordering, sorting, and covers stay Collection responsibilities. Collection still reads Track data through Library's internal Track contract and still looks up current membership in Collection storage. Bootstrap constructs Library once. Track views no longer receive a second-stage Collection injection, and Track no longer declares a membership lookup for Collection to implement.

This keeps the provider-owned contracts in [ADR 0004](./0004-module-api-contracts.md). Playlist and Playback depend on `library/api`. There is no consumer-owned membership lookup and no cycle between Track and Collection modules.

## Consequences

- Library is the owner of Track and Collection capabilities and of the contracts other modules use to read Tracks.
- Combined Track views, including fallback covers, come from one JOIN read inside Library.
- Collection keeps its membership rules, storage, and HTTP API as a Library internal area.
- Playlist and Playback stay separate modules and do not query Library storage.
- The former Track API shim, `CollectionMemberships` contract, and `WithCollections` wiring are gone.

## Alternatives considered

- **Keep separate Track and Collection modules.** That preserves the previous boundary, but Track and Collection still need each other's data, so initialization and cross-module contracts stay harder to maintain.
- **Orchestration module above Track and Collection.** A third module could assemble Track views, but every handler that returns a Track, including Playlist detail, would have to move there or be wrapped.
