package service

import (
	"context"
	"fmt"

	trackapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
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

// The *View methods perform an operation and resolve its TrackView together.
// Writes and their lookup share one transaction, so a failed lookup leaves
// nothing saved.

func (s *Service) CreateView(ctx context.Context, input CreateTrackInput) (TrackView, error) {
	return s.writeView(ctx, func(ctx context.Context) (*domain.Track, string, error) {
		track, err := s.Create(ctx, input)
		return track, "", err
	})
}

func (s *Service) EditMetadataView(ctx context.Context, id string, input EditMetadataInput) (TrackView, error) {
	return s.writeView(ctx, func(ctx context.Context) (*domain.Track, string, error) {
		track, err := s.EditMetadata(ctx, id, input)
		return track, "", err
	})
}

func (s *Service) ConfirmAudioUploadView(ctx context.Context, id, fileID string) (TrackView, error) {
	return s.writeView(ctx, func(ctx context.Context) (*domain.Track, string, error) {
		return s.confirmAudioUpload(ctx, id, fileID)
	})
}

func (s *Service) ConfirmCoverUploadView(ctx context.Context, id, fileID string) (TrackView, error) {
	return s.writeView(ctx, func(ctx context.Context) (*domain.Track, string, error) {
		return s.confirmCoverUpload(ctx, id, fileID)
	})
}

func (s *Service) GetByIDView(ctx context.Context, id string) (TrackView, error) {
	track, err := s.GetByID(ctx, id)
	if err != nil {
		return TrackView{}, err
	}
	return s.View(ctx, track)
}

func (s *Service) ListViews(ctx context.Context, token string, pageSize int) ([]TrackView, string, error) {
	tracks, next, err := s.List(ctx, token, pageSize)
	if err != nil {
		return nil, "", err
	}
	views, err := s.Views(ctx, tracks)
	if err != nil {
		return nil, "", err
	}
	return views, next, nil
}

// writeView runs write and resolves the written Track's view atomically. A
// rejection returned by write is committed and then reported.
func (s *Service) writeView(ctx context.Context, write func(context.Context) (*domain.Track, string, error)) (TrackView, error) {
	var view TrackView
	var rejection string
	run := func(ctx context.Context) error {
		track, reason, err := write(ctx)
		if err != nil {
			return err
		}
		if rejection = reason; rejection != "" {
			return nil
		}
		view, err = s.View(ctx, track)
		return err
	}
	var err error
	if s.tx == nil {
		err = run(ctx)
	} else {
		err = s.tx.WithinTransaction(ctx, run)
	}
	if _, err := confirmed(view.Track, rejection, err); err != nil {
		return TrackView{}, err
	}
	return view, nil
}
