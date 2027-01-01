package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/larb26656/My-sound/backend/internal/modules/playback/service"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
)

type Handler struct{ svc *service.Service }

func NewHandler(svc *service.Service) *Handler { return &Handler{svc: svc} }
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/:id/progress", h.get)
	r.PUT("/:id/progress", h.save)
	r.DELETE("/:id/progress", h.delete)
}

func (h *Handler) RegisterLatestRoute(r *gin.RouterGroup) {
	r.GET("", h.latest)
}

// @Summary Get latest playback progress
// @Tags Playback
// @Produce json
// @Security BearerAuth
// @Success 200 {object} httpx.SuccessResponse[progressResponse]
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/playback [get]
func (h *Handler) latest(c *gin.Context) {
	p, err := h.svc.GetLatestProgress(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toResponse(p)))
}

// @Summary Get playback progress
// @Tags Playback
// @Produce json
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Success 200 {object} httpx.SuccessResponse[progressResponse]
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/progress [get]
func (h *Handler) get(c *gin.Context) {
	p, err := h.svc.GetProgress(c.Request.Context(), c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toResponse(p)))
}

// @Summary Save playback progress
// @Tags Playback
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Param request body saveProgressRequest true "Playback progress"
// @Success 200 {object} httpx.SuccessResponse[progressResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/progress [put]
func (h *Handler) save(c *gin.Context) {
	var req saveProgressRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	p, err := h.svc.SaveProgress(c.Request.Context(), c.Param("id"), *req.PositionSeconds)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toResponse(p)))
}

// @Summary Discard playback progress
// @Tags Playback
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Success 204
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/progress [delete]
func (h *Handler) delete(c *gin.Context) {
	if err := h.svc.DeleteProgress(c.Request.Context(), c.Param("id")); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}
