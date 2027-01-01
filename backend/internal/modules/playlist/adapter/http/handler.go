package http

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
)

type Handler struct{ svc *service.Service }

func NewHandler(s *service.Service) *Handler { return &Handler{s} }

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("", h.create)
	r.GET("", h.list)
	r.GET("/:id", h.get)
	r.PATCH("/:id", h.edit)
	r.DELETE("/:id", h.delete)
	r.POST("/:id/tracks", h.add)
	r.DELETE("/:id/tracks/:trackId", h.remove)
	r.PUT("/:id/track-order", h.order)
	r.POST("/:id/cover/uploads", h.startCoverUpload)
	r.POST("/:id/cover/uploads/:fileId/confirm", h.confirmCoverUpload)
	r.DELETE("/:id/cover", h.removeCover)
}

// @Summary Create playlist
// @Tags Playlists
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body playlistRequest true "Playlist"
// @Success 201 {object} httpx.SuccessResponse[playlistResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Router /api/v1/playlists [post]
func (h *Handler) create(c *gin.Context) {
	var req playlistRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	view, err := h.svc.CreateView(c.Request.Context(), req.Name, req.Description)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, httpx.Success(toResponse(view)))
}

// @Summary List playlists
// @Tags Playlists
// @Produce json
// @Security BearerAuth
// @Param cursor query string false "Cursor from the previous page"
// @Param pageSize query int false "Page size (1-100, default 10)"
// @Success 200 {object} httpx.SuccessResponse[[]playlistResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Router /api/v1/playlists [get]
func (h *Handler) list(c *gin.Context) {
	req := httpx.NewCursorPageOption()
	if !httpx.BindQuery(c, &req) {
		return
	}
	views, next, err := h.svc.ListViews(c.Request.Context(), req.Cursor, req.PageSize)
	if err != nil {
		_ = c.Error(err)
		return
	}
	out := make([]playlistResponse, 0, len(views))
	for _, view := range views {
		out = append(out, toResponse(view))
	}
	c.JSON(http.StatusOK, httpx.Cursor(out, req.PageSize, next))
}

// @Summary Get playlist
// @Tags Playlists
// @Produce json
// @Security BearerAuth
// @Param id path string true "Playlist ID"
// @Param cursor query string false "Cursor from the previous page"
// @Param pageSize query int false "Page size (1-100, default 10)"
// @Success 200 {object} httpx.SuccessResponse[detailResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/playlists/{id} [get]
func (h *Handler) get(c *gin.Context) {
	req := httpx.NewCursorPageOption()
	if !httpx.BindQuery(c, &req) {
		return
	}
	d, next, err := h.svc.GetPage(c.Request.Context(), c.Param("id"), req.Cursor, req.PageSize)
	if err != nil {
		_ = c.Error(err)
		return
	}
	trackIDs := d.TrackIDs
	if trackIDs == nil {
		trackIDs = []string{}
	}
	c.JSON(http.StatusOK, httpx.SuccessWithMeta(
		detailResponse{toResponse(service.View{Playlist: d.Playlist, CoverURL: d.CoverURL}), trackIDs, d.Tracks},
		httpx.CursorMeta{NextCursor: next, PageSize: req.PageSize},
	))
}

// @Summary Edit playlist
// @Tags Playlists
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Playlist ID"
// @Param request body editRequest true "Playlist"
// @Success 200 {object} httpx.SuccessResponse[playlistResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/playlists/{id} [patch]
func (h *Handler) edit(c *gin.Context) {
	var req editRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	var description *string
	if req.Description != nil {
		if err := json.Unmarshal(req.Description, &description); err != nil {
			_ = c.Error(apperr.InvalidInput.New("Description must be a string or null"))
			return
		}
	}
	view, err := h.svc.EditView(c.Request.Context(), c.Param("id"), req.Name, description, req.Description != nil)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toResponse(view)))
}

// @Summary Delete playlist
// @Tags Playlists
// @Security BearerAuth
// @Param id path string true "Playlist ID"
// @Success 204
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/playlists/{id} [delete]
func (h *Handler) delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("id")); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary Add a ready track to playlist
// @Tags Playlists
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Playlist ID"
// @Param request body addTrackRequest true "Track"
// @Success 201 {object} httpx.SuccessResponse[playlistResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Router /api/v1/playlists/{id}/tracks [post]
func (h *Handler) add(c *gin.Context) {
	var req addTrackRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	view, err := h.svc.AddView(c.Request.Context(), c.Param("id"), req.TrackID)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, httpx.Success(toResponse(view)))
}

// @Summary Remove track from playlist
// @Tags Playlists
// @Produce json
// @Security BearerAuth
// @Param id path string true "Playlist ID"
// @Param trackId path string true "Track ID"
// @Success 200 {object} httpx.SuccessResponse[playlistResponse]
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/playlists/{id}/tracks/{trackId} [delete]
func (h *Handler) remove(c *gin.Context) {
	view, err := h.svc.RemoveView(c.Request.Context(), c.Param("id"), c.Param("trackId"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toResponse(view)))
}

// @Summary Reorder playlist tracks
// @Tags Playlists
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Playlist ID"
// @Param request body orderRequest true "Complete track order"
// @Success 200 {object} httpx.SuccessResponse[playlistResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Router /api/v1/playlists/{id}/track-order [put]
func (h *Handler) order(c *gin.Context) {
	var req orderRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	view, err := h.svc.ReorderView(c.Request.Context(), c.Param("id"), *req.TrackIDs)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toResponse(view)))
}
