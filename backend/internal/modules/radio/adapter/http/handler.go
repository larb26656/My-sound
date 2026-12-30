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
	c.JSON(http.StatusCreated, httpx.Success(toResponse(station)))
}

// @Summary List radio stations, newest first
// @Tags Radio
// @Produce json
// @Security BearerAuth
// @Success 200 {object} httpx.SuccessResponse[[]radioStationResponse]
// @Failure 401 {object} httpx.ErrorResponse
// @Router /api/v1/radio-stations [get]
func (h *Handler) list(c *gin.Context) {
	stations, err := h.svc.List(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}
	result := make([]radioStationResponse, 0, len(stations))
	for _, station := range stations {
		result = append(result, toResponse(station))
	}
	c.JSON(http.StatusOK, httpx.Success(result))
}
