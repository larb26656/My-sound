package service

import (
	"context"
	"fmt"

	fileapi "github.com/larb26656/My-sound/backend/internal/modules/file/api"
	libraryrepo "github.com/larb26656/My-sound/backend/internal/modules/library/repository"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
	"github.com/larb26656/My-sound/backend/internal/platform/cursor"
)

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
		view, err := s.withCoverURLs(ctx, viewFromRecord(record))
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, nil
}

func (s *Service) withCoverURLs(ctx context.Context, view TrackView) (TrackView, error) {
	coverURL, err := s.coverURL(ctx, view.Track.CoverFileID())
	if err != nil {
		return TrackView{}, err
	}
	displayURL, err := s.coverURL(ctx, view.DisplayCoverFileID)
	if err != nil {
		return TrackView{}, err
	}
	view.CoverURL = coverURL
	view.DisplayCoverURL = displayURL
	return view, nil
}

func (s *Service) coverURL(ctx context.Context, fileID *string) (*string, error) {
	if fileID == nil {
		return nil, nil
	}
	if s.files == nil {
		return fileapi.CoverURL(fileID), nil
	}
	return s.files.CoverURL(ctx, fileID)
}

func viewFromRecord(record libraryrepo.TrackView) TrackView {
	view := TrackView{Track: record.Track, Collection: record.Collection, DisplayCoverFileID: record.Track.CoverFileID()}
	if view.DisplayCoverFileID == nil && record.Collection != nil {
		view.DisplayCoverFileID = record.Collection.CoverFileID
	}
	return view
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
	record, err := s.views.GetByID(ctx, id)
	if err != nil {
		return TrackView{}, fmt.Errorf("get track: %w", err)
	}
	return s.withCoverURLs(ctx, viewFromRecord(record))
}

func (s *Service) ListViews(ctx context.Context, token string, pageSize int) ([]TrackView, string, error) {
	records, next, err := cursor.Paginate(token, pageSize,
		func(position *libraryrepo.TrackViewListCursor, limit int) ([]libraryrepo.TrackView, error) {
			return s.views.List(ctx, position, limit)
		},
		func(view libraryrepo.TrackView) libraryrepo.TrackViewListCursor {
			return libraryrepo.TrackViewListCursor{CreatedAt: view.Track.CreatedAt().UnixNano(), ID: view.Track.ID()}
		},
	)
	if err != nil {
		return nil, "", err
	}
	views := make([]TrackView, 0, len(records))
	for _, record := range records {
		view, err := s.withCoverURLs(ctx, viewFromRecord(record))
		if err != nil {
			return nil, "", err
		}
		views = append(views, view)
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
