package mcp

import (
	"context"
	"net/http"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	trackservice "github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	playlistservice "github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
)

type Handler struct{ http.Handler }

type tools struct {
	tracks    *trackservice.Service
	playlists *playlistservice.Service
}

type createTrackInput struct {
	Title  string `json:"title"`
	Artist string `json:"artist"`
}
type createTrackOutput struct {
	ID     string `json:"track_id"`
	Title  string `json:"title"`
	Artist string `json:"artist"`
	State  string `json:"state"`
}
type uploadInput struct {
	TrackID  string `json:"track_id"`
	Filename string `json:"filename"`
}
type uploadOutput struct {
	TrackID   string `json:"track_id"`
	FileID    string `json:"file_id"`
	UploadURL string `json:"upload_url"`
	ExpiresAt string `json:"expires_at"`
}
type confirmInput struct {
	TrackID string `json:"track_id"`
	FileID  string `json:"file_id"`
}
type trackOutput struct {
	ID              string `json:"track_id"`
	State           string `json:"state"`
	DurationSeconds int    `json:"duration_seconds"`
}
type playlistOutput struct {
	ID   string `json:"playlist_id"`
	Name string `json:"name"`
}
type addInput struct {
	PlaylistID string `json:"playlist_id"`
	TrackID    string `json:"track_id"`
}
type addOutput struct {
	PlaylistID string `json:"playlist_id"`
	TrackID    string `json:"track_id"`
	Added      bool   `json:"added"`
}

func NewServer(tracks *trackservice.Service, playlists *playlistservice.Service) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "my-sound", Version: "v1"}, nil)
	h := &tools{tracks: tracks, playlists: playlists}
	mcp.AddTool(s, &mcp.Tool{Name: "create_track", Description: "Create a draft Track. Then request an audio upload URL, upload the audio bytes with HTTP PUT, and confirm the upload.", InputSchema: &jsonschema.Schema{Type: "object", Required: []string{"title", "artist"}, Properties: map[string]*jsonschema.Schema{"title": {Type: "string"}, "artist": {Type: "string"}}}}, h.createTrack)
	mcp.AddTool(s, &mcp.Tool{Name: "start_track_audio_upload", Description: "Request a Presigned Put URL for a Track audio file. The caller must HTTP PUT the file bytes to upload_url before calling confirm_track_audio_upload.", InputSchema: &jsonschema.Schema{Type: "object", Required: []string{"track_id", "filename"}, Properties: map[string]*jsonschema.Schema{"track_id": {Type: "string"}, "filename": {Type: "string"}}}}, h.startUpload)
	mcp.AddTool(s, &mcp.Tool{Name: "confirm_track_audio_upload", Description: "Confirm an audio upload after the file bytes were PUT to the Presigned Put URL. Confirmation verifies the file and sets the Track ready.", InputSchema: &jsonschema.Schema{Type: "object", Required: []string{"track_id", "file_id"}, Properties: map[string]*jsonschema.Schema{"track_id": {Type: "string"}, "file_id": {Type: "string"}}}}, h.confirmUpload)
	mcp.AddTool(s, &mcp.Tool{Name: "list_playlists", Description: "List available Playlists and their IDs.", InputSchema: &jsonschema.Schema{Type: "object", Properties: map[string]*jsonschema.Schema{}}}, h.listPlaylists)
	mcp.AddTool(s, &mcp.Tool{Name: "add_track_to_playlist", Description: "Add a ready Track to a Playlist.", InputSchema: &jsonschema.Schema{Type: "object", Required: []string{"playlist_id", "track_id"}, Properties: map[string]*jsonschema.Schema{"playlist_id": {Type: "string"}, "track_id": {Type: "string"}}}}, h.addTrack)
	return s
}

func NewStreamableHandler(s *mcp.Server) *Handler {
	return &Handler{Handler: mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, &mcp.StreamableHTTPOptions{JSONResponse: true, Stateless: true})}
}

func (h *tools) createTrack(ctx context.Context, _ *mcp.CallToolRequest, in createTrackInput) (*mcp.CallToolResult, createTrackOutput, error) {
	t, err := h.tracks.Create(ctx, trackservice.CreateTrackInput{Title: in.Title, Artist: in.Artist})
	if err != nil {
		return nil, createTrackOutput{}, err
	}
	return nil, createTrackOutput{ID: t.ID(), Title: t.Title(), Artist: t.Artist(), State: string(t.State())}, nil
}

func (h *tools) startUpload(ctx context.Context, _ *mcp.CallToolRequest, in uploadInput) (*mcp.CallToolResult, uploadOutput, error) {
	u, err := h.tracks.StartAudioUpload(ctx, in.TrackID, in.Filename)
	if err != nil {
		return nil, uploadOutput{}, err
	}
	return nil, uploadOutput{TrackID: in.TrackID, FileID: u.FileID, UploadURL: u.PutURL, ExpiresAt: u.ExpiresAt.Format("2006-01-02T15:04:05Z07:00")}, nil
}

func (h *tools) confirmUpload(ctx context.Context, _ *mcp.CallToolRequest, in confirmInput) (*mcp.CallToolResult, trackOutput, error) {
	t, err := h.tracks.ConfirmAudioUpload(ctx, in.TrackID, in.FileID)
	if err != nil {
		return nil, trackOutput{}, err
	}
	return nil, trackOutput{ID: t.ID(), State: string(t.State()), DurationSeconds: t.DurationSeconds()}, nil
}

func (h *tools) listPlaylists(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, []playlistOutput, error) {
	ps, err := h.playlists.List(ctx)
	if err != nil {
		return nil, nil, err
	}
	out := make([]playlistOutput, 0, len(ps))
	for _, p := range ps {
		out = append(out, playlistOutput{ID: p.ID, Name: p.Name})
	}
	return nil, out, nil
}

func (h *tools) addTrack(ctx context.Context, _ *mcp.CallToolRequest, in addInput) (*mcp.CallToolResult, addOutput, error) {
	_, err := h.playlists.Add(ctx, in.PlaylistID, in.TrackID)
	if err != nil {
		return nil, addOutput{}, err
	}
	return nil, addOutput{PlaylistID: in.PlaylistID, TrackID: in.TrackID, Added: true}, nil
}
