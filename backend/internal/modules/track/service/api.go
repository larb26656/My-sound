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
	view, err := s.View(ctx, t)
	if err != nil {
		return trackapi.PlaylistTrack{}, err
	}
	return trackapi.PlaylistTrack{ID: t.ID(), Title: t.Title(), Artist: t.Artist(), CoverURL: coverURL(t.CoverFileID()), DisplayCoverURL: coverURL(view.DisplayCoverFileID), DurationSeconds: t.DurationSeconds(), State: string(t.State())}, nil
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
		result[t.ID()] = trackapi.CollectionTrack{ID: t.ID(), Title: t.Title(), Artist: t.Artist(), CoverURL: coverURL(t.CoverFileID()), DisplayCoverURL: coverURL(view.DisplayCoverFileID), DurationSeconds: t.DurationSeconds(), State: string(t.State())}
	}
	return result, nil
}

func coverURL(fileID *string) *string {
	if fileID == nil {
		return nil
	}
	url := "/media/" + *fileID
	return &url
}
