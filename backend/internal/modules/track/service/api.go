package service

import (
	"context"
	"fmt"

	trackapi "github.com/larb26656/My-sound/backend/internal/modules/track/api"
)

// DurationSeconds returns the duration of a track.
func (s *Service) DurationSeconds(ctx context.Context, id string) (int, error) {
	track, err := s.GetByID(ctx, id)
	if err != nil {
		return 0, err
	}
	return track.DurationSeconds(), nil
}

// PlaylistTrack returns the track information exposed to playlists.
func (s *Service) PlaylistTrack(ctx context.Context, id string) (trackapi.PlaylistTrack, error) {
	t, err := s.GetByID(ctx, id)
	if err != nil {
		return trackapi.PlaylistTrack{}, err
	}
	var coverURL *string
	if id := t.CoverFileID(); id != nil {
		url := "/media/" + *id
		coverURL = &url
	}
	return trackapi.PlaylistTrack{ID: t.ID(), Title: t.Title(), Artist: t.Artist(), CoverURL: coverURL, DurationSeconds: t.DurationSeconds(), State: string(t.State())}, nil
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
	for _, t := range tracks {
		var coverURL *string
		if id := t.CoverFileID(); id != nil {
			url := "/media/" + *id
			coverURL = &url
		}
		result[t.ID()] = trackapi.CollectionTrack{ID: t.ID(), Title: t.Title(), Artist: t.Artist(), CoverURL: coverURL, DurationSeconds: t.DurationSeconds(), State: string(t.State())}
	}
	return result, nil
}
