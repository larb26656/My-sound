package api

import libraryapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"

// CollectionTracks exposes Track data needed by Collections.
type CollectionTracks = libraryapi.CollectionTracks

// CollectionTrack is the Track information exposed to Collections.
type CollectionTrack = libraryapi.CollectionTrack

// CollectionTrackReady is the State of a Track that can be played.
const CollectionTrackReady = libraryapi.CollectionTrackReady

// CollectionMemberships is declared by Track and implemented by the module
// that owns Collection membership (see ADR 0013). Implementations must not
// call back into Track reads that resolve membership.
type CollectionMemberships = libraryapi.CollectionMemberships

// CollectionMembership describes the Collection a Track belongs to.
type CollectionMembership = libraryapi.CollectionMembership
