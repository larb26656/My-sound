package service

import (
	"context"
	"fmt"

	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/domain"
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/library/track/api"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

// GetDetail returns a Collection and its Tracks in the requested order.
func (s *Service) GetDetail(ctx context.Context, id string, order TrackSort) (*Detail, error) {
	if err := order.validate(); err != nil {
		return nil, err
	}
	var detail *Detail
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		collection, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		memberships, err := s.repo.ListMemberships(ctx, id)
		if err != nil {
			return err
		}
		ids := make([]string, 0, len(memberships))
		for _, m := range memberships {
			ids = append(ids, m.TrackID())
		}
		tracks, err := s.tracks.CollectionTracks(ctx, ids)
		if err != nil {
			return err
		}
		coverURL, err := s.files.CoverURL(ctx, collection.CoverFileID())
		if err != nil {
			return fmt.Errorf("resolve collection cover URL: %w", err)
		}
		detail = &Detail{Collection: collection, CoverURL: coverURL, Tracks: make([]MemberTrack, 0, len(memberships))}
		for _, m := range memberships {
			track, ok := tracks[m.TrackID()]
			if !ok {
				return fmt.Errorf("member track %s is missing", m.TrackID())
			}
			detail.Tracks = append(detail.Tracks, MemberTrack{Membership: m, Track: track})
		}
		order.apply(detail.Tracks)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("get collection detail: %w", err)
	}
	return detail, nil
}

// AddTrack appends a ready Track to a Collection. An explicit move leaves the
// previous Collection in the same transaction.
func (s *Service) AddTrack(ctx context.Context, input AddTrackInput) (MemberTrack, error) {
	var added MemberTrack
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		collection, err := s.repo.GetByID(ctx, input.CollectionID)
		if err != nil {
			return err
		}
		tracks, err := s.tracks.CollectionTracks(ctx, []string{input.TrackID})
		if err != nil {
			return err
		}
		track, ok := tracks[input.TrackID]
		if !ok {
			return apperr.ResourceNotFound.New("Track not found")
		}
		members, err := s.repo.ListMemberships(ctx, input.CollectionID)
		if err != nil {
			return err
		}
		owners, err := s.repo.CollectionsOfTracks(ctx, []string{input.TrackID})
		if err != nil {
			return err
		}
		current := owners[input.TrackID]
		membership, err := collection.AdmitTrack(domain.Admission{
			TrackID:    input.TrackID,
			Ready:      track.State == trackapi.CollectionTrackReady,
			Current:    current,
			MoveFromID: input.MoveFromCollectionID,
		}, members, s.now())
		if err != nil {
			return err
		}
		if current != nil {
			if err := s.repo.RemoveMembership(ctx, current.ID(), input.TrackID); err != nil {
				return err
			}
		}
		if err := s.repo.AddMembership(ctx, membership); err != nil {
			return err
		}
		// Reload so Track data derived from membership reflects the change.
		tracks, err = s.tracks.CollectionTracks(ctx, []string{input.TrackID})
		if err != nil {
			return err
		}
		added = MemberTrack{Membership: membership, Track: tracks[input.TrackID]}
		return nil
	})
	if err != nil {
		return MemberTrack{}, fmt.Errorf("add track to collection: %w", err)
	}
	return added, nil
}

// RemoveTrack detaches a Track from a Collection and keeps the Track.
func (s *Service) RemoveTrack(ctx context.Context, collectionID, trackID string) error {
	if err := s.repo.RemoveMembership(ctx, collectionID, trackID); err != nil {
		return fmt.Errorf("remove track from collection: %w", err)
	}
	return nil
}
