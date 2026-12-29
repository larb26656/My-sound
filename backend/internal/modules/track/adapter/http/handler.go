package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/larb26656/plot/backend/internal/modules/track/service"
	httpx "github.com/larb26656/plot/backend/internal/platform/http"
)

type Handler struct{ svc *service.Service }

func NewHandler(svc *service.Service) *Handler { return &Handler{svc: svc} }
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("", h.create)
	r.GET("", h.list)
	r.GET("/:id", h.get)
	r.PUT("/:id/metadata", h.editMetadata)
	r.POST("/:id/ready", h.markReady)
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
	t, err := h.svc.Create(c.Request.Context(), service.CreateTrackInput{Title: req.Title, Artist: req.Artist, CoverKey: req.CoverKey, AudioKey: req.AudioKey, DurationSeconds: req.DurationSeconds})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, httpx.Success(toResponse(t)))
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
	c.JSON(http.StatusOK, httpx.Success(toResponse(t)))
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
	c.JSON(http.StatusOK, httpx.Success(toResponse(t)))
}

// @Summary Mark a track ready
// @Tags Tracks
// @Produce json
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Success 200 {object} httpx.SuccessResponse[trackResponse]
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/ready [post]
func (h *Handler) markReady(c *gin.Context) {
	t, err := h.svc.MarkReady(c.Request.Context(), c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toResponse(t)))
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
	result := make([]trackResponse, 0, len(tracks))
	for _, track := range tracks {
		result = append(result, toResponse(track))
	}
	c.JSON(http.StatusOK, httpx.Cursor(result, req.PageSize, next))
}
