package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/model"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
)

type transcriptRequest struct {
	Revision             *int                      `json:"revision" binding:"required"`
	RebindToCurrentAudio bool                      `json:"rebindToCurrentAudio"`
	Segments             []model.TranscriptSegment `json:"segments" binding:"required"`
}

// @Summary Get a track transcript
// @Tags Tracks
// @Produce json
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Success 200 {object} httpx.SuccessResponse[model.Transcript]
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/transcript [get]
func (h *Handler) getTranscript(c *gin.Context) {
	t, err := h.svc.GetTranscript(c.Request.Context(), c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(t))
}

// @Summary Replace a track transcript
// @Tags Tracks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Param request body transcriptRequest true "Transcript"
// @Success 200 {object} httpx.SuccessResponse[model.Transcript]
// @Success 201 {object} httpx.SuccessResponse[model.Transcript]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/transcript [put]
func (h *Handler) putTranscript(c *gin.Context) {
	var req transcriptRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	t, created, err := h.svc.PutTranscript(c.Request.Context(), c.Param("id"), service.TranscriptInput{Revision: *req.Revision, Rebind: req.RebindToCurrentAudio, Segments: req.Segments})
	if err != nil {
		_ = c.Error(err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	c.JSON(status, httpx.Success(t))
}
