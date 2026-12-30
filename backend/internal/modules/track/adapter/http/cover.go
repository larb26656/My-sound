package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
)

// @Summary Start a track cover upload
// @Tags Tracks
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Param request body startAudioUploadRequest true "Upload"
// @Success 201 {object} httpx.SuccessResponse[uploadResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/cover/uploads [post]
func (h *Handler) startCoverUpload(c *gin.Context) {
	var req startAudioUploadRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	u, err := h.svc.StartCoverUpload(c.Request.Context(), c.Param("id"), req.Filename)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, httpx.Success(uploadResponse{FileID: u.FileID, UploadURL: u.PutURL, ExpiresAt: u.ExpiresAt}))
}

// @Summary Confirm a track cover upload
// @Tags Tracks
// @Produce json
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Param fileId path string true "File ID"
// @Success 200 {object} httpx.SuccessResponse[trackResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/cover/uploads/{fileId}/confirm [post]
func (h *Handler) confirmCoverUpload(c *gin.Context) {
	view, err := h.svc.ConfirmCoverUploadView(c.Request.Context(), c.Param("id"), c.Param("fileId"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toResponse(view)))
}

// @Summary Remove a track cover
// @Tags Tracks
// @Security BearerAuth
// @Param id path string true "Track ID"
// @Success 204
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/tracks/{id}/cover [delete]
func (h *Handler) removeCover(c *gin.Context) {
	if err := h.svc.RemoveCover(c.Request.Context(), c.Param("id")); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}
