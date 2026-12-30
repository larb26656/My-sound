package service

import (
	"context"
	"fmt"

	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

// DurationSeconds returns the duration of a track.
func (s *Service) DurationSeconds(ctx context.Context, id string) (int, error) {
	track, err := s.GetByID(ctx, id)
	if err != nil {
		return 0, err
	}
	return track.DurationSeconds(), nil
}

// PlaylistTracks returns the track information exposed to playlists, in the
// order of ids, resolving Collection membership with the Track views.
func (s *Service) PlaylistTracks(ctx context.Context, ids []string) ([]trackapi.PlaylistTrack, error) {
	result := make([]trackapi.PlaylistTrack, 0, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	tracks, err := s.repo.ListByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("load playlist tracks: %w", err)
	}
	views, err := s.Views(ctx, tracks)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]trackapi.PlaylistTrack, len(views))
	for _, view := range views {
		t := view.Track
		track := trackapi.PlaylistTrack{ID: t.ID(), Title: t.Title(), Artist: t.Artist(), CoverURL: fileapi.CoverURL(t.CoverFileID()), DisplayCoverURL: fileapi.CoverURL(view.DisplayCoverFileID), DurationSeconds: t.DurationSeconds(), State: string(t.State())}
		if view.Collection != nil {
			track.Collection = &trackapi.PlaylistTrackCollection{ID: view.Collection.CollectionID, Name: view.Collection.Name, Type: view.Collection.Type}
		}
		byID[t.ID()] = track
	}
	for _, id := range ids {
		track, ok := byID[id]
		if !ok {
			return nil, apperr.ResourceNotFound.New("Track not found")
		}
		result = append(result, track)
	}
	return result, nil
}

// CollectionTracks returns the Track information exposed to Collections.
func (s *Service) CollectionTracks(ctx context.Context, ids []string) (map[string]trackapi.CollectionTrack, error) {
	result := make(map[string]trackapi.CollectionTrack, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	tracks, err := s.repo.ListByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("load collection tracks: %w", err)
	}
	views, err := s.Views(ctx, tracks)
	if err != nil {
		return nil, err
	}
	for _, view := range views {
		t := view.Track
		result[t.ID()] = trackapi.CollectionTrack{ID: t.ID(), Title: t.Title(), Artist: t.Artist(), CoverURL: fileapi.CoverURL(t.CoverFileID()), DisplayCoverURL: fileapi.CoverURL(view.DisplayCoverFileID), DurationSeconds: t.DurationSeconds(), State: string(t.State())}
	}
	return result, nil
}
