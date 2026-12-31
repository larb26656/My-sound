package service

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

func cloneString(value *string) *string {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}

func editCollection(c *model.Collection, name string, description *string, kind model.Type, now time.Time) error {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 200 {
		return apperr.InvalidInput.New("Name must contain 1 to 200 characters")
	}
	var normalized *string
	if description != nil {
		value := strings.TrimSpace(*description)
		if utf8.RuneCountInString(value) > 1000 {
			return apperr.InvalidInput.New("Description must contain at most 1000 characters")
		}
		if value != "" {
			normalized = &value
		}
	}
	if kind != model.Album && kind != model.Show {
		return apperr.InvalidInput.New("Type must be album or show")
	}
	c.Name, c.Description, c.Type, c.UpdatedAt = name, normalized, kind, now.UTC()
	return nil
}

type admission struct {
	TrackID    string
	Ready      bool
	Current    *model.Collection
	MoveFromID string
}

var ErrTrackInAnotherCollection = apperr.Definition{Kind: apperr.KindConflict, Code: "TRACK_IN_ANOTHER_COLLECTION"}

func admitTrack(c *model.Collection, a admission, members []model.Membership, now time.Time) (model.Membership, error) {
	if !a.Ready {
		return model.Membership{}, apperr.ResourceConflict.New("Track is not ready")
	}
	switch {
	case a.Current == nil:
		if a.MoveFromID != "" {
			return model.Membership{}, apperr.ResourceConflict.New("Track no longer belongs to that collection")
		}
	case a.Current.ID == c.ID:
		return model.Membership{}, apperr.ResourceConflict.New("Track is already in this collection")
	case a.Current.ID != a.MoveFromID:
		detail := struct {
			Collection struct {
				ID   string     `json:"id"`
				Name string     `json:"name"`
				Type model.Type `json:"type"`
			} `json:"collection"`
		}{}
		detail.Collection.ID, detail.Collection.Name, detail.Collection.Type = a.Current.ID, a.Current.Name, a.Current.Type
		return model.Membership{}, ErrTrackInAnotherCollection.New("Track belongs to another collection").WithDetail(detail)
	}
	position := 0
	for _, member := range members {
		position = max(position, member.Position+1)
	}
	return model.Membership{TrackID: a.TrackID, CollectionID: c.ID, Position: position, AddedAt: now.UTC()}, nil
}

func reorderTracks(members []model.Membership, trackIDs []string) ([]model.Membership, error) {
	mismatch := apperr.ResourceConflict.New("Track order does not match collection")
	if len(trackIDs) != len(members) {
		return nil, mismatch
	}
	remaining := make(map[string]model.Membership, len(members))
	for _, m := range members {
		remaining[m.TrackID] = m
	}
	reordered := make([]model.Membership, 0, len(trackIDs))
	for position, id := range trackIDs {
		m, ok := remaining[id]
		if !ok {
			return nil, mismatch
		}
		delete(remaining, id)
		m.Position = position
		reordered = append(reordered, m)
	}
	return reordered, nil
}
