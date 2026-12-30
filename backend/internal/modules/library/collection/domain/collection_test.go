package domain_test

import (
	"strings"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/domain"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/stretchr/testify/require"
)

var createdAt = time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)

func ptr(value string) *string { return &value }

func requireCode(t *testing.T, err error, want apperr.Definition) {
	t.Helper()
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, want, failure.Definition)
}

func newCollection(t *testing.T, name string) *domain.Collection {
	t.Helper()
	collection, err := domain.NewCollection(domain.Details{Name: name, Description: ptr("Late songs"), Type: domain.Album}, createdAt)
	require.NoError(t, err)
	return collection
}

var invalidDetails = map[string]domain.Details{
	"BlankName":       {Name: "  ", Type: domain.Album},
	"LongName":        {Name: strings.Repeat("a", 201), Type: domain.Album},
	"LongDescription": {Name: "Mix", Description: ptr(strings.Repeat("a", 1001)), Type: domain.Album},
	"MissingType":     {Name: "Mix"},
	"UnknownType":     {Name: "Mix", Type: "general"},
}

func TestNewCollection(t *testing.T) {
	for _, kind := range []domain.Type{domain.Album, domain.Show} {
		t.Run("Creates "+string(kind), func(t *testing.T) {
			// Arrange
			now := createdAt.In(time.FixedZone("ICT", 7*60*60))
			// Act
			collection, err := domain.NewCollection(domain.Details{Name: "  Night Drive ", Description: ptr(" Late songs "), Type: kind}, now)
			// Assert
			require.NoError(t, err)
			require.NotEmpty(t, collection.ID())
			require.Equal(t, "Night Drive", collection.Name())
			require.Equal(t, ptr("Late songs"), collection.Description())
			require.Equal(t, kind, collection.Type())
			require.Nil(t, collection.CoverFileID())
			require.Equal(t, createdAt, collection.CreatedAt())
			require.Equal(t, createdAt, collection.UpdatedAt())
		})
	}
	t.Run("CountsLengthLimitsInCharacters", func(t *testing.T) {
		// Arrange
		details := domain.Details{Name: strings.Repeat("é", 200), Description: ptr(strings.Repeat("é", 1000)), Type: domain.Show}
		// Act
		collection, err := domain.NewCollection(details, createdAt)
		// Assert
		require.NoError(t, err)
		require.Equal(t, details, collection.Details())
	})
	t.Run("StoresBlankDescriptionAsAbsent", func(t *testing.T) {
		// Arrange
		details := domain.Details{Name: "Mix", Description: ptr("   "), Type: domain.Album}
		// Act
		collection, err := domain.NewCollection(details, createdAt)
		// Assert
		require.NoError(t, err)
		require.Nil(t, collection.Description())
	})
	for name, details := range invalidDetails {
		t.Run("Rejects"+name, func(t *testing.T) {
			// Act
			collection, err := domain.NewCollection(details, createdAt)
			// Assert
			requireCode(t, err, apperr.InvalidInput)
			require.Nil(t, collection)
		})
	}
}

func TestEdit(t *testing.T) {
	t.Run("ReplacesDetailsAndKeepsIdentityAndCover", func(t *testing.T) {
		// Arrange
		collection := newCollection(t, "Night Drive")
		collection.SetCover(ptr("cover"), createdAt)
		id, later := collection.ID(), createdAt.Add(time.Hour)
		details := domain.Details{Name: "Weekly Talk", Type: domain.Show}
		// Act
		err := collection.Edit(details, later)
		// Assert
		require.NoError(t, err)
		require.Equal(t, details, collection.Details())
		require.Equal(t, id, collection.ID())
		require.Equal(t, ptr("cover"), collection.CoverFileID())
		require.Equal(t, createdAt, collection.CreatedAt())
		require.Equal(t, later, collection.UpdatedAt())
	})
	for name, details := range invalidDetails {
		t.Run("KeepsCollectionWhenRejecting"+name, func(t *testing.T) {
			// Arrange
			collection := newCollection(t, "Night Drive")
			before := collection.Details()
			// Act
			err := collection.Edit(details, createdAt.Add(time.Hour))
			// Assert
			requireCode(t, err, apperr.InvalidInput)
			require.Equal(t, before, collection.Details())
			require.Equal(t, createdAt, collection.UpdatedAt())
		})
	}
	t.Run("IsolatesDescriptionFromCallers", func(t *testing.T) {
		// Arrange
		collection := newCollection(t, "Night Drive")
		description := "Original"
		require.NoError(t, collection.Edit(domain.Details{Name: "Mix", Description: &description, Type: domain.Album}, createdAt))
		// Act
		description = "changed"
		*collection.Description() = "changed"
		*collection.Details().Description = "changed"
		// Assert
		require.Equal(t, ptr("Original"), collection.Description())
	})
}

func TestSetCover(t *testing.T) {
	t.Run("AttachesCopyOfCover", func(t *testing.T) {
		// Arrange
		collection := newCollection(t, "Night Drive")
		fileID, later := "cover", createdAt.Add(time.Hour)
		// Act
		collection.SetCover(&fileID, later)
		fileID = "changed"
		*collection.CoverFileID() = "changed"
		// Assert
		require.Equal(t, ptr("cover"), collection.CoverFileID())
		require.Equal(t, later, collection.UpdatedAt())
	})
	t.Run("DetachesCover", func(t *testing.T) {
		// Arrange
		collection := newCollection(t, "Night Drive")
		collection.SetCover(ptr("cover"), createdAt)
		later := createdAt.Add(time.Hour)
		// Act
		collection.SetCover(nil, later)
		// Assert
		require.Nil(t, collection.CoverFileID())
		require.Equal(t, later, collection.UpdatedAt())
	})
}

func TestRestoreCollection(t *testing.T) {
	t.Run("RestoresStoredState", func(t *testing.T) {
		// Arrange
		stored := domain.StoredCollection{ID: "id", Name: "Talk", Description: ptr("Weekly"), Type: domain.Show, CoverFileID: ptr("cover"), CreatedAt: createdAt, UpdatedAt: createdAt.Add(time.Hour)}
		// Act
		collection, err := domain.RestoreCollection(stored)
		// Assert
		require.NoError(t, err)
		require.Equal(t, stored, domain.StoredCollection{ID: collection.ID(), Name: collection.Name(), Description: collection.Description(), Type: collection.Type(), CoverFileID: collection.CoverFileID(), CreatedAt: collection.CreatedAt(), UpdatedAt: collection.UpdatedAt()})
	})
	invalid := map[string]domain.StoredCollection{
		"BlankID":     {ID: " ", Name: "Talk", Type: domain.Show},
		"UnknownType": {ID: "id", Name: "Talk", Type: "general"},
	}
	for name, stored := range invalid {
		t.Run("Rejects"+name, func(t *testing.T) {
			// Act
			_, err := domain.RestoreCollection(stored)
			// Assert
			require.Error(t, err)
		})
	}
}
