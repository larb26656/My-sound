package mcp

import (
	"context"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/larb26656/My-sound/backend/internal/modules/library/track/model"
	trackservice "github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
)

type Handler struct{ tracks *trackservice.Service }

func NewHandler(svc *trackservice.Service) *Handler { return &Handler{tracks: svc} }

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
type transcriptGetInput struct {
	TrackID string `json:"track_id" jsonschema:"Track ID"`
}
type transcriptPutInput struct {
	TrackID              string              `json:"track_id" jsonschema:"Track ID"`
	Revision             int                 `json:"revision" jsonschema:"Use 0 for a new transcript; otherwise use the current revision"`
	RebindToCurrentAudio bool                `json:"rebind_to_current_audio,omitempty" jsonschema:"Confirm binding to the current audio if it has changed"`
	Segments             []transcriptSegment `json:"segments" jsonschema:"Complete replacement transcript segments"`
}
type transcriptSegment struct {
	ID      string  `json:"id"`
	Text    string  `json:"text"`
	Speaker *string `json:"speaker,omitempty"`
	StartMs *int64  `json:"startMs,omitempty"`
	EndMs   *int64  `json:"endMs,omitempty"`
}

func (h *Handler) RegisterTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "get_track_note", Description: "Read a track note as Markdown."}, h.getNote)
	mcp.AddTool(s, &mcp.Tool{Name: "put_track_note", Description: "Replace a track note with Markdown."}, h.putNote)
	mcp.AddTool(s, &mcp.Tool{Name: "create_track", Description: "Create a draft Track. Then request an audio upload URL, upload the audio bytes with HTTP PUT, and confirm the upload.", InputSchema: &jsonschema.Schema{Type: "object", Required: []string{"title", "artist"}, Properties: map[string]*jsonschema.Schema{"title": {Type: "string"}, "artist": {Type: "string"}}}}, h.createTrack)
	mcp.AddTool(s, &mcp.Tool{Name: "start_track_audio_upload", Description: "Request a Presigned Put URL for a Track audio file. The caller must HTTP PUT the file bytes to upload_url before calling confirm_track_audio_upload.", InputSchema: &jsonschema.Schema{Type: "object", Required: []string{"track_id", "filename"}, Properties: map[string]*jsonschema.Schema{"track_id": {Type: "string"}, "filename": {Type: "string"}}}}, h.startUpload)
	mcp.AddTool(s, &mcp.Tool{Name: "confirm_track_audio_upload", Description: "Confirm an audio upload after the file bytes were PUT to the Presigned Put URL. Confirmation verifies the file and sets the Track ready.", InputSchema: &jsonschema.Schema{Type: "object", Required: []string{"track_id", "file_id"}, Properties: map[string]*jsonschema.Schema{"track_id": {Type: "string"}, "file_id": {Type: "string"}}}}, h.confirmUpload)
	mcp.AddTool(s, &mcp.Tool{Name: "get_track_transcript", Description: "Read a Track transcript, including its revision and whether its audio binding is current."}, h.getTranscript)
	mcp.AddTool(s, &mcp.Tool{Name: "put_track_transcript", Description: "Create or replace the complete transcript for a Track with attached audio. Use revision 0 to create; for updates first read the current revision. Set rebind_to_current_audio to confirm a changed audio binding."}, h.putTranscript)
}

func (h *Handler) getTranscript(ctx context.Context, _ *mcp.CallToolRequest, in transcriptGetInput) (*mcp.CallToolResult, *model.Transcript, error) {
	t, err := h.tracks.GetTranscript(ctx, in.TrackID)
	return nil, t, err
}

func (h *Handler) putTranscript(ctx context.Context, _ *mcp.CallToolRequest, in transcriptPutInput) (*mcp.CallToolResult, *model.Transcript, error) {
	var segments []model.TranscriptSegment
	if in.Segments != nil {
		segments = make([]model.TranscriptSegment, len(in.Segments))
		for i, segment := range in.Segments {
			segments[i] = model.TranscriptSegment{ID: segment.ID, Text: segment.Text, Speaker: segment.Speaker, StartMs: segment.StartMs, EndMs: segment.EndMs}
		}
	}
	t, _, err := h.tracks.PutTranscript(ctx, in.TrackID, trackservice.TranscriptInput{Revision: in.Revision, Rebind: in.RebindToCurrentAudio, Segments: segments})
	return nil, t, err
}

func (h *Handler) createTrack(ctx context.Context, _ *mcp.CallToolRequest, in createTrackInput) (*mcp.CallToolResult, createTrackOutput, error) {
	t, err := h.tracks.Create(ctx, trackservice.CreateTrackInput{Title: in.Title, Artist: in.Artist})
	if err != nil {
		return nil, createTrackOutput{}, err
	}
	return nil, createTrackOutput{ID: t.ID, Title: t.Title, Artist: t.Artist, State: string(t.State)}, nil
}

func (h *Handler) startUpload(ctx context.Context, _ *mcp.CallToolRequest, in uploadInput) (*mcp.CallToolResult, uploadOutput, error) {
	u, err := h.tracks.StartAudioUpload(ctx, in.TrackID, in.Filename)
	if err != nil {
		return nil, uploadOutput{}, err
	}
	return nil, uploadOutput{TrackID: in.TrackID, FileID: u.FileID, UploadURL: u.PutURL, ExpiresAt: u.ExpiresAt.Format("2006-01-02T15:04:05Z07:00")}, nil
}

func (h *Handler) confirmUpload(ctx context.Context, _ *mcp.CallToolRequest, in confirmInput) (*mcp.CallToolResult, trackOutput, error) {
	t, err := h.tracks.ConfirmAudioUpload(ctx, in.TrackID, in.FileID)
	if err != nil {
		return nil, trackOutput{}, err
	}
	return nil, trackOutput{ID: t.ID, State: string(t.State), DurationSeconds: t.DurationSeconds}, nil
}
