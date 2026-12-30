package service

import (
	"context"
	"fmt"

	trackapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"
)

var _ trackapi.CollectionMemberships = (*Service)(nil)

// MembershipsForTracks reports each Track's Collection. It reads only
// Collection storage, because Track reads call it.
func (s *Service) MembershipsForTracks(ctx context.Context, trackIDs []string) (map[string]trackapi.CollectionMembership, error) {
	collections, err := s.repo.CollectionsOfTracks(ctx, trackIDs)
	if err != nil {
		return nil, fmt.Errorf("look up collection memberships: %w", err)
	}
	result := make(map[string]trackapi.CollectionMembership, len(collections))
	for trackID, c := range collections {
		result[trackID] = trackapi.CollectionMembership{CollectionID: c.ID(), Name: c.Name(), Type: string(c.Type()), CoverFileID: c.CoverFileID()}
	}
	return result, nil
}
