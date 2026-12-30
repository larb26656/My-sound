package mcp

import (
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	collectionmcp "github.com/larb26656/My-sound/backend/internal/modules/library/collection/adapter/mcp"
	collectionservice "github.com/larb26656/My-sound/backend/internal/modules/library/collection/service"
	trackmcp "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/mcp"
	trackservice "github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	playlistmcp "github.com/larb26656/My-sound/backend/internal/modules/playlist/adapter/mcp"
	playlistservice "github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
)

type Handler struct{ http.Handler }

func NewServer(tracks *trackservice.Service, playlists *playlistservice.Service, collections *collectionservice.Service) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "my-sound", Version: "v1"}, nil)
	trackmcp.NewHandler(tracks).RegisterTools(s)
	playlistmcp.NewHandler(playlists).RegisterTools(s)
	collectionmcp.NewHandler(collections).RegisterTools(s)
	return s
}

func NewStreamableHandler(s *mcp.Server) *Handler {
	return &Handler{Handler: mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, &mcp.StreamableHTTPOptions{JSONResponse: true, Stateless: true})}
}
