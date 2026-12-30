// Package service composes Library's Track and Collection capabilities.
package service

import (
	"context"

	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	libraryapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"
	collectionrepo "github.com/larb26656/My-sound/backend/internal/modules/library/collection/repository"
	collectionsvc "github.com/larb26656/My-sound/backend/internal/modules/library/collection/service"
	libraryrepo "github.com/larb26656/My-sound/backend/internal/modules/library/repository"
	trackrepo "github.com/larb26656/My-sound/backend/internal/modules/library/track/repository"
	tracksvc "github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
)

var (
	_ libraryapi.Tracks         = (*Service)(nil)
	_ libraryapi.PlaylistTracks = (*Service)(nil)
)

// Service owns Track and Collection operations as distinct internal areas.
type Service struct {
	tracks      *tracksvc.Service
	collections *collectionsvc.Service
}

// New wires Track and Collection inside Library. Combined Track views read
// Collection membership from the JOIN repository.
func New(tracks trackrepo.Repository, collections collectionrepo.Repository, views libraryrepo.TrackViews, files fileapi.Files, tx database.Transactor) *Service {
	trackService := tracksvc.New(tracks).WithFiles(files, tx).WithViews(views)
	collectionService := collectionsvc.New(collections, trackService, files, tx)
	return &Service{tracks: trackService, collections: collectionService}
}

// Tracks returns the Track application service used by Library HTTP and MCP.
func (s *Service) Tracks() *tracksvc.Service { return s.tracks }

// Collections returns the Collection application service used by Library HTTP.
func (s *Service) Collections() *collectionsvc.Service { return s.collections }

// DurationSeconds returns the duration of a Track.
func (s *Service) DurationSeconds(ctx context.Context, id string) (int, error) {
	return s.tracks.DurationSeconds(ctx, id)
}

// PlaylistTracks returns the Track information exposed to playlists.
func (s *Service) PlaylistTracks(ctx context.Context, ids []string) ([]libraryapi.PlaylistTrack, error) {
	return s.tracks.PlaylistTracks(ctx, ids)
}
