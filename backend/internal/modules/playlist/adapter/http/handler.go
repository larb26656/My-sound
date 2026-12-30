package http

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
)

type Handler struct{ svc *service.Service }

func NewHandler(s *service.Service) *Handler { return &Handler{s} }

func (h *Handler) playlistResponse(c *gin.Context, p *domain.Playlist) (playlistResponse, bool) {
	coverURL, err := h.svc.CoverURL(c.Request.Context(), p.CoverFileID)
	if err != nil {
		_ = c.Error(err)
		return playlistResponse{}, false
	}
	return toResponse(p, coverURL), true
}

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
	p, err := h.svc.Create(c.Request.Context(), req.Name, req.Description)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response, ok := h.playlistResponse(c, p)
	if !ok {
		return
	}
	c.JSON(http.StatusCreated, httpx.Success(response))
}

// @Summary List playlists
// @Tags Playlists
// @Produce json
// @Security BearerAuth
// @Success 200 {object} httpx.SuccessResponse[[]playlistResponse]
// @Router /api/v1/playlists [get]
func (h *Handler) list(c *gin.Context) {
	ps, err := h.svc.List(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}
	out := make([]playlistResponse, 0, len(ps))
	for _, p := range ps {
		response, ok := h.playlistResponse(c, p)
		if !ok {
			return
		}
		out = append(out, response)
	}
	c.JSON(http.StatusOK, httpx.Success(out))
}

// @Summary Get playlist
// @Tags Playlists
// @Produce json
// @Security BearerAuth
// @Param id path string true "Playlist ID"
// @Success 200 {object} httpx.SuccessResponse[detailResponse]
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/playlists/{id} [get]
func (h *Handler) get(c *gin.Context) {
	d, err := h.svc.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	response, ok := h.playlistResponse(c, d.Playlist)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, httpx.Success(detailResponse{response, d.Tracks}))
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
	p, err := h.svc.Edit(c.Request.Context(), c.Param("id"), req.Name, description, req.Description != nil)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response, ok := h.playlistResponse(c, p)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, httpx.Success(response))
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
	p, err := h.svc.Add(c.Request.Context(), c.Param("id"), req.TrackID)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response, ok := h.playlistResponse(c, p)
	if !ok {
		return
	}
	c.JSON(http.StatusCreated, httpx.Success(response))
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
	p, err := h.svc.Remove(c.Request.Context(), c.Param("id"), c.Param("trackId"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	response, ok := h.playlistResponse(c, p)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, httpx.Success(response))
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
	p, err := h.svc.Reorder(c.Request.Context(), c.Param("id"), *req.TrackIDs)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response, ok := h.playlistResponse(c, p)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, httpx.Success(response))
}
