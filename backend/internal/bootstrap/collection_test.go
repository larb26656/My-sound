package bootstrap_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/bootstrap"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

const collectionsPath = "/api/v1/collections"

type collectionData struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Type        string  `json:"type"`
	CoverURL    *string `json:"cover_url"`
}

// newCollectionAPI returns the assembled app and an authenticated handler for it.
func newCollectionAPI(t *testing.T) (*bootstrap.App, http.Handler) {
	t.Helper()
	app := newTestApp(t, "test-secret")
	t.Cleanup(app.Close)
	return app, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer test-secret")
		app.Router.ServeHTTP(w, r)
	})
}

func createCollection(t *testing.T, api http.Handler, body map[string]any) collectionData {
	t.Helper()
	return testkit.DecodeSuccess[collectionData](t, testkit.Request(t, api, http.MethodPost, collectionsPath, body, http.StatusCreated))
}

func TestCreateCollection(t *testing.T) {
	for _, kind := range []string{"album", "show"} {
		t.Run("Creates "+kind, func(t *testing.T) {
			// Arrange
			_, api := newCollectionAPI(t)
			// Act
			created := createCollection(t, api, map[string]any{"name": "  Night Drive ", "description": "Late songs", "type": kind})
			// Assert
			require.NotEmpty(t, created.ID)
			require.Equal(t, "Night Drive", created.Name)
			require.NotNil(t, created.Description)
			require.Equal(t, "Late songs", *created.Description)
			require.Equal(t, kind, created.Type)
		})
	}
	t.Run("StoresBlankDescriptionAsAbsent", func(t *testing.T) {
		// Arrange
		_, api := newCollectionAPI(t)
		// Act
		created := createCollection(t, api, map[string]any{"name": "Night Drive", "description": "  ", "type": "album"})
		// Assert
		require.Nil(t, created.Description)
	})
	invalid := map[string]map[string]any{
		"UnknownType":          {"name": "Mix", "type": "general"},
		"MissingType":          {"name": "Mix"},
		"BlankName":            {"name": "  ", "type": "album"},
		"LongName":             {"name": strings.Repeat("a", 201), "type": "album"},
		"LongDescription":      {"name": "Mix", "description": strings.Repeat("a", 1001), "type": "show"},
		"NonStringDescription": {"name": "Mix", "description": 1, "type": "show"},
	}
	for name, body := range invalid {
		t.Run("Rejects"+name, func(t *testing.T) {
			// Arrange
			_, api := newCollectionAPI(t)
			// Act
			failure := testkit.DecodeFailure(t, testkit.Request(t, api, http.MethodPost, collectionsPath, body, http.StatusBadRequest))
			// Assert
			require.Equal(t, "VALIDATION", failure.Code)
		})
	}
}

func TestGetCollection(t *testing.T) {
	t.Run("ReturnsPersistedCollection", func(t *testing.T) {
		// Arrange
		_, api := newCollectionAPI(t)
		created := createCollection(t, api, map[string]any{"name": "Weekly Talk", "description": "Interviews", "type": "show"})
		// Act
		got := testkit.DecodeSuccess[collectionData](t, testkit.Request(t, api, http.MethodGet, collectionsPath+"/"+created.ID, nil, http.StatusOK))
		// Assert
		require.Equal(t, created, got)
	})
	t.Run("ReturnsNotFoundWhenCollectionDoesNotExist", func(t *testing.T) {
		// Arrange
		_, api := newCollectionAPI(t)
		// Act
		missing := testkit.DecodeFailure(t, testkit.Request(t, api, http.MethodGet, collectionsPath+"/missing", nil, http.StatusNotFound))
		// Assert
		require.Equal(t, "NOT_FOUND", missing.Code)
	})
}

func listCollections(t *testing.T, api http.Handler) []collectionData {
	t.Helper()
	return testkit.DecodeSuccess[[]collectionData](t, testkit.Request(t, api, http.MethodGet, collectionsPath, nil, http.StatusOK))
}

func TestListCollections(t *testing.T) {
	t.Run("ReturnsEmptyListWhenNoneExist", func(t *testing.T) {
		// Arrange
		_, api := newCollectionAPI(t)
		// Act
		listed := listCollections(t, api)
		// Assert
		require.NotNil(t, listed)
		require.Empty(t, listed)
	})
	t.Run("ReturnsNewestFirst", func(t *testing.T) {
		// Arrange
		app, api := newCollectionAPI(t)
		newer := createCollection(t, api, map[string]any{"name": "Newer", "type": "album"})
		older := createCollection(t, api, map[string]any{"name": "Older", "type": "show"})
		_, err := app.Pool.Exec(`UPDATE collections SET created_at = 1 WHERE id = ?`, older.ID)
		require.NoError(t, err)
		// Act
		listed := listCollections(t, api)
		// Assert
		require.Equal(t, []collectionData{newer, older}, listed)
	})
	t.Run("RequiresAuthentication", func(t *testing.T) {
		// Arrange
		app, _ := newCollectionAPI(t)
		// Act & Assert
		testkit.Request(t, app.Router, http.MethodGet, collectionsPath, nil, http.StatusUnauthorized)
	})
}
