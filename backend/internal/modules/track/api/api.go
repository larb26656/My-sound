// Package api is a compatibility shim for Modules that still consume the
// former Track API. New callers should use the Library API.
package api

import libraryapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"

// Tracks exposes track information needed by other modules.
type Tracks = libraryapi.Tracks

// PlaylistTracks exposes track data needed by playlists.
type PlaylistTracks = libraryapi.PlaylistTracks

// PlaylistTrack is the Track information exposed to playlists.
type PlaylistTrack = libraryapi.PlaylistTrack
