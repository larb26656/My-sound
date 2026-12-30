package service

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/sort"
)

// ReorderTracks replaces a Collection's manual order and returns the result.
func (s *Service) ReorderTracks(ctx context.Context, input ReorderTracksInput) (*Detail, error) {
	var detail *Detail
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		collection, err := s.repo.GetByID(ctx, input.CollectionID)
		if err != nil {
			return err
		}
		members, err := s.repo.ListMemberships(ctx, input.CollectionID)
		if err != nil {
			return err
		}
		reordered, err := collection.ReorderTracks(members, input.TrackIDs)
		if err != nil {
			return err
		}
		if err := s.repo.UpdateMembershipPositions(ctx, reordered); err != nil {
			return err
		}
		detail, err = s.GetDetail(ctx, input.CollectionID, TrackSort{})
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("reorder collection tracks: %w", err)
	}
	return detail, nil
}

func (o TrackSort) validate() error {
	for _, direction := range []sort.Direction{o.TitleSort, o.AddedAtSort, o.DurationSort} {
		if direction != "" && !direction.Valid() {
			return apperr.InvalidInput.New("Sort direction must be asc or desc")
		}
	}
	return nil
}

// apply reorders tracks, which arrive in manual order, for display only.
func (o TrackSort) apply(tracks []MemberTrack) {
	if o == (TrackSort{}) {
		return
	}
	slices.SortFunc(tracks, func(a, b MemberTrack) int {
		return cmp.Or(
			directed(o.TitleSort, strings.Compare(strings.ToLower(a.Track.Title), strings.ToLower(b.Track.Title))),
			directed(o.AddedAtSort, a.Membership.AddedAt().Compare(b.Membership.AddedAt())),
			directed(o.DurationSort, cmp.Compare(a.Track.DurationSeconds, b.Track.DurationSeconds)),
			strings.Compare(a.Track.ID, b.Track.ID),
		)
	})
}

func directed(direction sort.Direction, comparison int) int {
	switch direction {
	case sort.Asc:
		return comparison
	case sort.Desc:
		return -comparison
	}
	return 0
}
