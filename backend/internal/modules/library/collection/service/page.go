package service

import (
	"context"
	"fmt"

	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/cursor"
	"github.com/larb26656/My-sound/backend/internal/platform/sort"
)

type collectionTrackCursor struct {
	Version      int            `json:"version"`
	AfterID      string         `json:"afterId"`
	TitleSort    sort.Direction `json:"titleSort"`
	AddedAtSort  sort.Direction `json:"addedAtSort"`
	DurationSort sort.Direction `json:"durationSort"`
}

// GetDetailPage returns a Collection and one page of its Tracks in the requested order.
func (s *Service) GetDetailPage(ctx context.Context, id string, order TrackSort, token string, pageSize int) (*Detail, string, error) {
	detail, err := s.GetDetail(ctx, id, order)
	if err != nil {
		return nil, "", err
	}
	return s.PaginateDetail(detail, order, token, pageSize)
}

// PaginateDetail returns one page of an already loaded Collection detail.
func (s *Service) PaginateDetail(detail *Detail, order TrackSort, token string, pageSize int) (*Detail, string, error) {
	start, err := collectionPageStart(detail.Tracks, order, token)
	if err != nil {
		return nil, "", err
	}
	if pageSize < 1 || pageSize > 100 {
		return nil, "", apperr.InvalidInput.New("Invalid page size")
	}
	end := start + pageSize
	if end > len(detail.Tracks) {
		end = len(detail.Tracks)
	}
	next := ""
	if end < len(detail.Tracks) {
		next, err = encodeCollectionAfter(detail.Tracks[end-1].Track.ID, order)
		if err != nil {
			return nil, "", err
		}
	}
	detail.Tracks = detail.Tracks[start:end]
	return detail, next, nil
}

func collectionPageStart(tracks []MemberTrack, order TrackSort, token string) (int, error) {
	if token == "" {
		return 0, nil
	}
	var decoded collectionTrackCursor
	if err := cursor.Decode(token, &decoded); err != nil || decoded.Version != 1 {
		return 0, apperr.InvalidInput.New("Invalid cursor")
	}
	if decoded.AfterID == "" {
		return 0, apperr.InvalidInput.New("Invalid cursor")
	}
	if decoded.TitleSort != order.TitleSort || decoded.AddedAtSort != order.AddedAtSort || decoded.DurationSort != order.DurationSort {
		return 0, apperr.InvalidInput.New("Invalid cursor")
	}
	for i, track := range tracks {
		if track.Track.ID == decoded.AfterID {
			return i + 1, nil
		}
	}
	return 0, apperr.InvalidInput.New("Invalid cursor")
}

func encodeCollectionAfter(id string, order TrackSort) (string, error) {
	next, err := cursor.Encode(collectionTrackCursor{
		Version: 1, AfterID: id,
		TitleSort: order.TitleSort, AddedAtSort: order.AddedAtSort, DurationSort: order.DurationSort,
	})
	if err != nil {
		return "", fmt.Errorf("encode cursor: %w", err)
	}
	return next, nil
}
