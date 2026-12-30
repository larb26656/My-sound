package service

import (
	"context"
	"fmt"

	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	libraryapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/library/track/api"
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
// order of ids, from the combined Track view read.
func (s *Service) PlaylistTracks(ctx context.Context, ids []string) ([]libraryapi.PlaylistTrack, error) {
	result := make([]libraryapi.PlaylistTrack, 0, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	views, err := s.viewsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]TrackView, len(views))
	for _, view := range views {
		byID[view.Track.ID()] = view
	}
	for _, id := range ids {
		view, ok := byID[id]
		if !ok {
			return nil, apperr.ResourceNotFound.New("Track not found")
		}
		result = append(result, playlistTrack(view))
	}
	return result, nil
}

// CollectionTracks returns the Track information exposed to Collections.
func (s *Service) CollectionTracks(ctx context.Context, ids []string) (map[string]trackapi.CollectionTrack, error) {
	result := make(map[string]trackapi.CollectionTrack, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	views, err := s.viewsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, view := range views {
		result[view.Track.ID()] = collectionTrack(view)
	}
	return result, nil
}

func (s *Service) viewsByIDs(ctx context.Context, ids []string) ([]TrackView, error) {
	records, err := s.views.ListByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("load track views: %w", err)
	}
	views := make([]TrackView, 0, len(records))
	for _, record := range records {
		views = append(views, viewFromRecord(record))
	}
	return views, nil
}

func playlistTrack(view TrackView) libraryapi.PlaylistTrack {
	t := view.Track
	track := libraryapi.PlaylistTrack{ID: t.ID(), Title: t.Title(), Artist: t.Artist(), CoverURL: fileapi.CoverURL(t.CoverFileID()), DisplayCoverURL: fileapi.CoverURL(view.DisplayCoverFileID), DurationSeconds: t.DurationSeconds(), State: string(t.State())}
	if view.Collection != nil {
		track.Collection = &libraryapi.PlaylistTrackCollection{ID: view.Collection.ID, Name: view.Collection.Name, Type: view.Collection.Type}
	}
	return track
}

func collectionTrack(view TrackView) trackapi.CollectionTrack {
	t := view.Track
	return trackapi.CollectionTrack{ID: t.ID(), Title: t.Title(), Artist: t.Artist(), CoverURL: fileapi.CoverURL(t.CoverFileID()), DisplayCoverURL: fileapi.CoverURL(view.DisplayCoverFileID), DurationSeconds: t.DurationSeconds(), State: string(t.State())}
}
