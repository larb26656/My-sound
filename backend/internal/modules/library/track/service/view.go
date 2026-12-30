package service

import (
	"context"
	"fmt"

	trackapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"
	libraryrepo "github.com/larb26656/My-sound/backend/internal/modules/library/repository"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/cursor"
)

// WithCollections lets Track views include Collection membership when a
// combined JOIN reader is not wired.
func (s *Service) WithCollections(collections trackapi.CollectionMemberships) *Service {
	s.collections = collections
	return s
}

// WithViews lets Track views read Collection membership from a combined JOIN.
func (s *Service) WithViews(views libraryrepo.TrackViews) *Service {
	s.views = views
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

// Views resolves the data presented with Tracks, in the same order. Every Track
// representation should be built from it.
func (s *Service) Views(ctx context.Context, tracks []*domain.Track) ([]TrackView, error) {
	if s.views != nil {
		return s.joinedViews(ctx, tracks)
	}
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
		views = append(views, trackView(t, memberships[t.ID()]))
	}
	return views, nil
}

func (s *Service) joinedViews(ctx context.Context, tracks []*domain.Track) ([]TrackView, error) {
	views := make([]TrackView, 0, len(tracks))
	if len(tracks) == 0 {
		return views, nil
	}
	ids := make([]string, 0, len(tracks))
	for _, t := range tracks {
		ids = append(ids, t.ID())
	}
	records, err := s.views.ListByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("resolve track collections: %w", err)
	}
	byID := make(map[string]libraryrepo.TrackView, len(records))
	for _, record := range records {
		byID[record.Track.ID()] = record
	}
	for _, t := range tracks {
		record, ok := byID[t.ID()]
		if !ok {
			return nil, fmt.Errorf("resolve track collections: track %s is missing", t.ID())
		}
		views = append(views, viewFromRecord(record))
	}
	return views, nil
}

func trackView(t *domain.Track, membership trackapi.CollectionMembership) TrackView {
	view := TrackView{Track: t, DisplayCoverFileID: t.CoverFileID()}
	if membership.CollectionID == "" {
		return view
	}
	view.Collection = &membership
	if view.DisplayCoverFileID == nil {
		view.DisplayCoverFileID = membership.CoverFileID
	}
	return view
}

func viewFromRecord(record libraryrepo.TrackView) TrackView {
	if record.Collection == nil {
		return trackView(record.Track, trackapi.CollectionMembership{})
	}
	return trackView(record.Track, trackapi.CollectionMembership{
		CollectionID: record.Collection.ID,
		Name:         record.Collection.Name,
		Type:         record.Collection.Type,
		CoverFileID:  record.Collection.CoverFileID,
	})
}

// The *View methods perform an operation and resolve its TrackView together.
// Writes and view resolution share one transaction, so a failed view read
// leaves nothing saved.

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
	if s.views != nil {
		record, err := s.views.GetByID(ctx, id)
		if err != nil {
			return TrackView{}, fmt.Errorf("get track: %w", err)
		}
		return viewFromRecord(record), nil
	}
	track, err := s.GetByID(ctx, id)
	if err != nil {
		return TrackView{}, err
	}
	return s.View(ctx, track)
}

func (s *Service) ListViews(ctx context.Context, token string, pageSize int) ([]TrackView, string, error) {
	if s.views != nil {
		records, next, err := cursor.Paginate(token, pageSize,
			func(position *repository.TrackListCursor, limit int) ([]libraryrepo.TrackView, error) {
				return s.views.List(ctx, position, limit)
			},
			func(view libraryrepo.TrackView) repository.TrackListCursor {
				return repository.TrackListCursor{CreatedAt: view.Track.CreatedAt().UnixNano(), ID: view.Track.ID()}
			},
		)
		if err != nil {
			return nil, "", err
		}
		views := make([]TrackView, 0, len(records))
		for _, record := range records {
			views = append(views, viewFromRecord(record))
		}
		return views, next, nil
	}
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
