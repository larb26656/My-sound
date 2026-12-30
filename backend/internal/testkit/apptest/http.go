package apptest

import (
	"net/http"
)

// WithBearer sends requests through the assembled router with a Bearer token.
func WithBearer(app *App, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+token)
		app.Router.ServeHTTP(w, r)
	})
}
