package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

type Playlist struct {
	ID          string
	Name        string
	Description *string
	CoverFileID *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	TrackIDs    []string
}

func New(name string, description *string, now time.Time) (*Playlist, error) {
	p := &Playlist{ID: uuid.NewString(), CreatedAt: now.UTC(), TrackIDs: []string{}}
	if err := p.Edit(name, description, now); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *Playlist) Edit(name string, description *string, now time.Time) error {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 200 {
		return apperr.InvalidInput.New("Name must contain 1 to 200 characters")
	}
	p.Name = name
	p.Description = description
	p.UpdatedAt = now.UTC()
	return nil
}

func (p *Playlist) Add(id string, now time.Time) error {
	for _, v := range p.TrackIDs {
		if v == id {
			return apperr.ResourceConflict.New("Track is already in playlist")
		}
	}
	p.TrackIDs = append(p.TrackIDs, id)
	p.UpdatedAt = now.UTC()
	return nil
}

func (p *Playlist) Remove(id string, now time.Time) error {
	for i, v := range p.TrackIDs {
		if v == id {
			p.TrackIDs = append(p.TrackIDs[:i], p.TrackIDs[i+1:]...)
			p.UpdatedAt = now.UTC()
			return nil
		}
	}
	return apperr.ResourceNotFound.New("Track is not in playlist")
}

func (p *Playlist) Reorder(ids []string, now time.Time) error {
	if len(ids) != len(p.TrackIDs) {
		return apperr.ResourceConflict.New("Track order does not match playlist")
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range p.TrackIDs {
		seen[id] = true
	}
	for _, id := range ids {
		if !seen[id] {
			return apperr.ResourceConflict.New("Track order does not match playlist")
		}
		delete(seen, id)
	}
	p.TrackIDs = append([]string{}, ids...)
	p.UpdatedAt = now.UTC()
	return nil
}
