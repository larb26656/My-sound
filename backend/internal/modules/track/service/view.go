package service

import (
	"context"
	"fmt"

	trackapi "github.com/larb26656/My-sound/backend/internal/modules/track/api"
	"github.com/larb26656/My-sound/backend/internal/modules/track/domain"
)

// WithCollections lets Track views include Collection membership.
func (s *Service) WithCollections(collections trackapi.CollectionMemberships) *Service {
	s.collections = collections
	return s
}

// View resolves the data presented with one Track.
func (s *Service) View(ctx context.Context, track *domain.Track) (TrackView, error) {
	views, err := s.Views(ctx, []*domain.Track{track})
	if err != nil {
		return TrackView{}, err
	}
	return views[0], nil
}

// Views resolves the data presented with Tracks, in the same order, using one
// membership lookup. Every Track representation should be built from it.
func (s *Service) Views(ctx context.Context, tracks []*domain.Track) ([]TrackView, error) {
	var memberships map[string]trackapi.CollectionMembership
	if s.collections != nil && len(tracks) > 0 {
		ids := make([]string, 0, len(tracks))
		for _, t := range tracks {
			ids = append(ids, t.ID())
		}
		var err error
		if memberships, err = s.collections.MembershipsForTracks(ctx, ids); err != nil {
			return nil, fmt.Errorf("resolve track collections: %w", err)
		}
	}
	views := make([]TrackView, 0, len(tracks))
	for _, t := range tracks {
		view := TrackView{Track: t, DisplayCoverFileID: t.CoverFileID()}
		if m, ok := memberships[t.ID()]; ok {
			view.Collection = &m
			if view.DisplayCoverFileID == nil {
				view.DisplayCoverFileID = m.CoverFileID
			}
		}
		views = append(views, view)
	}
	return views, nil
}
