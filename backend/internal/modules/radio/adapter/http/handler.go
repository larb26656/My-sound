package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/larb26656/My-sound/backend/internal/modules/radio/service"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
)

type Handler struct{ svc *service.Service }

func NewHandler(svc *service.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("", h.create)
	r.GET("", h.list)
	r.PUT("/:id", h.edit)
	r.DELETE("/:id", h.delete)
	r.POST("/:id/cover/uploads", h.startCoverUpload)
	r.POST("/:id/cover/uploads/:fileId/confirm", h.confirmCoverUpload)
	r.DELETE("/:id/cover", h.removeCover)
}

// @Summary Create a radio station
// @Tags Radio
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body createRadioStationRequest true "Radio station"
// @Success 201 {object} httpx.SuccessResponse[radioStationResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Router /api/v1/radio-stations [post]
func (h *Handler) create(c *gin.Context) {
	var req createRadioStationRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	station, err := h.svc.Create(c.Request.Context(), service.CreateRadioStationInput{Name: req.Name, StreamURL: req.StreamURL})
	if err != nil {
		_ = c.Error(err)
		return
	}
	cover, err := h.svc.CoverURL(c.Request.Context(), station.CoverFileID())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, httpx.Success(toResponse(station, cover)))
}

// @Summary List radio stations, newest first
// @Tags Radio
// @Produce json
// @Security BearerAuth
// @Param cursor query string false "Cursor from the previous page"
// @Param pageSize query int false "Page size (1-100, default 10)"
// @Success 200 {object} httpx.SuccessResponse[[]radioStationResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Router /api/v1/radio-stations [get]
func (h *Handler) list(c *gin.Context) {
	req := httpx.NewCursorPageOption()
	if !httpx.BindQuery(c, &req) {
		return
	}
	stations, next, err := h.svc.List(c.Request.Context(), req.Cursor, req.PageSize)
	if err != nil {
		_ = c.Error(err)
		return
	}
	result := make([]radioStationResponse, 0, len(stations))
	for _, station := range stations {
		cover, err := h.svc.CoverURL(c.Request.Context(), station.CoverFileID())
		if err != nil {
			_ = c.Error(err)
			return
		}
		result = append(result, toResponse(station, cover))
	}
	c.JSON(http.StatusOK, httpx.Cursor(result, req.PageSize, next))
}

// @Summary Edit a radio station
// @Tags Radio
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Radio station ID"
// @Param request body editRadioStationRequest true "Radio station"
// @Success 200 {object} httpx.SuccessResponse[radioStationResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/radio-stations/{id} [put]
func (h *Handler) edit(c *gin.Context) {
	var req editRadioStationRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	station, err := h.svc.Edit(c.Request.Context(), c.Param("id"), service.EditRadioStationInput{Name: req.Name, StreamURL: req.StreamURL})
	if err != nil {
		_ = c.Error(err)
		return
	}
	cover, err := h.svc.CoverURL(c.Request.Context(), station.CoverFileID())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toResponse(station, cover)))
}

// @Summary Delete a radio station
// @Tags Radio
// @Security BearerAuth
// @Param id path string true "Radio station ID"
// @Success 204
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/radio-stations/{id} [delete]
func (h *Handler) delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("id")); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}
