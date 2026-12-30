package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

const (
	maxNameLength        = 200
	maxDescriptionLength = 1000
)

// Type classifies a Collection as an Album or a Show.
type Type string

const (
	Album Type = "album"
	Show  Type = "show"
)

func (t Type) valid() bool { return t == Album || t == Show }

// Collection is an Album or Show that groups Tracks.
type Collection struct {
	id          string
	name        string
	description *string
	kind        Type
	coverFileID *string
	createdAt   time.Time
	updatedAt   time.Time
}

// Details are the editable properties of a Collection.
type Details struct {
	Name        string
	Description *string
	Type        Type
}

// NewCollection creates a Collection. A blank description is stored as absent.
func NewCollection(details Details, now time.Time) (*Collection, error) {
	collection := &Collection{id: uuid.NewString(), createdAt: now.UTC()}
	if err := collection.Edit(details, now); err != nil {
		return nil, err
	}
	return collection, nil
}

// Edit replaces the Collection's details. The Collection is unchanged when
// any value is invalid. A blank description is stored as absent.
func (c *Collection) Edit(details Details, now time.Time) error {
	name := strings.TrimSpace(details.Name)
	if name == "" || utf8.RuneCountInString(name) > maxNameLength {
		return apperr.InvalidInput.New("Name must contain 1 to 200 characters")
	}
	var normalized *string
	if details.Description != nil {
		value := strings.TrimSpace(*details.Description)
		if utf8.RuneCountInString(value) > maxDescriptionLength {
			return apperr.InvalidInput.New("Description must contain at most 1000 characters")
		}
		if value != "" {
			normalized = &value
		}
	}
	if !details.Type.valid() {
		return apperr.InvalidInput.New("Type must be album or show")
	}
	c.name, c.description, c.kind, c.updatedAt = name, normalized, details.Type, now.UTC()
	return nil
}

// SetCover attaches a ready cover File, or detaches the cover when fileID is nil.
func (c *Collection) SetCover(fileID *string, now time.Time) {
	c.coverFileID, c.updatedAt = cloneString(fileID), now.UTC()
}

// StoredCollection is the persisted state of a Collection.
type StoredCollection struct {
	ID, Name             string
	Description          *string
	Type                 Type
	CoverFileID          *string
	CreatedAt, UpdatedAt time.Time
}

// RestoreCollection reconstructs a persisted Collection.
func RestoreCollection(stored StoredCollection) (*Collection, error) {
	if strings.TrimSpace(stored.ID) == "" {
		return nil, fmt.Errorf("invalid collection ID")
	}
	if !stored.Type.valid() {
		return nil, fmt.Errorf("invalid collection type %q", stored.Type)
	}
	return &Collection{
		id:          stored.ID,
		name:        stored.Name,
		description: cloneString(stored.Description),
		kind:        stored.Type,
		coverFileID: cloneString(stored.CoverFileID),
		createdAt:   stored.CreatedAt,
		updatedAt:   stored.UpdatedAt,
	}, nil
}

// Details returns the Collection's current editable properties.
func (c *Collection) Details() Details {
	return Details{Name: c.name, Description: cloneString(c.description), Type: c.kind}
}

func (c *Collection) ID() string           { return c.id }
func (c *Collection) Name() string         { return c.name }
func (c *Collection) Description() *string { return cloneString(c.description) }
func (c *Collection) Type() Type           { return c.kind }
func (c *Collection) CoverFileID() *string { return cloneString(c.coverFileID) }
func (c *Collection) CreatedAt() time.Time { return c.createdAt }
func (c *Collection) UpdatedAt() time.Time { return c.updatedAt }

func cloneString(value *string) *string {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}
