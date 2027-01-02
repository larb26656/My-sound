package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
)

type noteResponse struct {
	Content string `json:"content" binding:"required"`
}

type noteRequest struct {
	Content *string `json:"content" binding:"required"`
}

// @Summary Get a track note
// @Tags Tracks
// @Produce json
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Success 200 {object} httpx.SuccessResponse[noteResponse]
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/note [get]
func (h *Handler) getNote(c *gin.Context) {
	note, err := h.svc.GetNote(c.Request.Context(), c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(noteResponse{Content: note.Content}))
}

// @Summary Replace a track note
// @Tags Tracks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Param request body noteRequest true "Note"
// @Success 200 {object} httpx.SuccessResponse[noteResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/note [put]
func (h *Handler) putNote(c *gin.Context) {
	var req noteRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	note, err := h.svc.PutNote(c.Request.Context(), c.Param("id"), *req.Content)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(noteResponse{Content: note.Content}))
}
