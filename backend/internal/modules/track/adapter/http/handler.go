package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/larb26656/My-sound/backend/internal/modules/track/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/track/service"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
)

type Handler struct{ svc *service.Service }

func NewHandler(svc *service.Service) *Handler { return &Handler{svc: svc} }
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("", h.create)
	r.GET("", h.list)
	r.GET("/:id", h.get)
	r.GET("/:id/audio", h.getAudio)
	r.PUT("/:id/metadata", h.editMetadata)
	r.DELETE("/:id", h.delete)
	r.POST("/:id/audio/uploads", h.startAudioUpload)
	r.POST("/:id/audio/uploads/:fileId/confirm", h.confirmAudioUpload)
	r.POST("/:id/cover/uploads", h.startCoverUpload)
	r.POST("/:id/cover/uploads/:fileId/confirm", h.confirmCoverUpload)
	r.DELETE("/:id/cover", h.removeCover)
}

// @Summary Create a track
// @Tags Tracks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body createRequest true "Track"
// @Success 201 {object} httpx.SuccessResponse[trackResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Router /api/v1/tracks [post]
func (h *Handler) create(c *gin.Context) {
	var req createRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	t, err := h.svc.Create(c.Request.Context(), service.CreateTrackInput{Title: req.Title, Artist: req.Artist, AudioKey: req.AudioKey, DurationSeconds: req.DurationSeconds})
	if err != nil {
		_ = c.Error(err)
		return
	}
	h.respond(c, http.StatusCreated, t)
}

// @Summary Get a track
// @Tags Tracks
// @Produce json
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Success 200 {object} httpx.SuccessResponse[trackResponse]
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id} [get]
func (h *Handler) get(c *gin.Context) {
	t, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	h.respond(c, http.StatusOK, t)
}

// @Summary Edit track metadata
// @Tags Tracks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Param request body editMetadataRequest true "Metadata"
// @Success 200 {object} httpx.SuccessResponse[trackResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/metadata [put]
func (h *Handler) editMetadata(c *gin.Context) {
	var req editMetadataRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	t, err := h.svc.EditMetadata(c.Request.Context(), c.Param("id"), service.EditMetadataInput{Title: req.Title, Artist: req.Artist})
	if err != nil {
		_ = c.Error(err)
		return
	}
	h.respond(c, http.StatusOK, t)
}

// @Summary Delete a track from the library
// @Tags Tracks
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Success 204
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id} [delete]
func (h *Handler) delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("id")); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary List tracks, newest first
// @Tags Tracks
// @Produce json
// @Security BearerAuth
// @Param cursor query string false "Cursor from the previous page"
// @Param pageSize query int false "Page size (1-100, default 10)"
// @Success 200 {object} httpx.SuccessResponse[[]trackResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Router /api/v1/tracks [get]
func (h *Handler) list(c *gin.Context) {
	req := httpx.NewCursorPageOption()
	if !httpx.BindQuery(c, &req) {
		return
	}
	tracks, next, err := h.svc.List(c.Request.Context(), req.Cursor, req.PageSize)
	if err != nil {
		_ = c.Error(err)
		return
	}
	views, err := h.svc.Views(c.Request.Context(), tracks)
	if err != nil {
		_ = c.Error(err)
		return
	}
	result := make([]trackResponse, 0, len(views))
	for _, view := range views {
		result = append(result, toResponse(view))
	}
	c.JSON(http.StatusOK, httpx.Cursor(result, req.PageSize, next))
}

// @Summary Start a track audio upload
// @Tags Tracks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Param request body startAudioUploadRequest true "Upload"
// @Success 201 {object} httpx.SuccessResponse[uploadResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/audio/uploads [post]
func (h *Handler) startAudioUpload(c *gin.Context) {
	var req startAudioUploadRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	u, err := h.svc.StartAudioUpload(c.Request.Context(), c.Param("id"), req.Filename)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, httpx.Success(uploadResponse{FileID: u.FileID, UploadURL: u.PutURL, ExpiresAt: u.ExpiresAt}))
}

// @Summary Confirm a track audio upload
// @Tags Tracks
// @Produce json
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Param fileId path string true "File ID"
// @Success 200 {object} httpx.SuccessResponse[trackResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/audio/uploads/{fileId}/confirm [post]
func (h *Handler) confirmAudioUpload(c *gin.Context) {
	t, err := h.svc.ConfirmAudioUpload(c.Request.Context(), c.Param("id"), c.Param("fileId"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	h.respond(c, http.StatusOK, t)
}

// @Summary Get a temporary track audio URL
// @Tags Tracks
// @Produce json
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Success 200 {object} httpx.SuccessResponse[audioResponse]
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/audio [get]
func (h *Handler) getAudio(c *gin.Context) {
	read, err := h.svc.GetAudioURL(c.Request.Context(), c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, httpx.Success(audioResponse{URL: read.URL, ExpiresAt: read.ExpiresAt}))
}

func (h *Handler) respond(c *gin.Context, status int, t *domain.Track) {
	view, err := h.svc.View(c.Request.Context(), t)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(status, httpx.Success(toResponse(view)))
}
