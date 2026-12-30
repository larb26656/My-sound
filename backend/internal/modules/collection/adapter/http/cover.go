package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
)

type coverUploadRequest struct {
	Filename string `json:"filename" binding:"required"`
}
type coverUploadResponse struct {
	FileID    string    `json:"file_id" binding:"required"`
	UploadURL string    `json:"upload_url" binding:"required"`
	ExpiresAt time.Time `json:"expires_at" binding:"required"`
}

// @Summary Start a collection cover upload
// @Tags Collections
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Collection ID"
// @Param request body coverUploadRequest true "Upload"
// @Success 201 {object} httpx.SuccessResponse[coverUploadResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/collections/{id}/cover/uploads [post]
func (h *Handler) startCoverUpload(c *gin.Context) {
	var req coverUploadRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	u, err := h.svc.StartCoverUpload(c.Request.Context(), c.Param("id"), req.Filename)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, httpx.Success(coverUploadResponse{FileID: u.FileID, UploadURL: u.PutURL, ExpiresAt: u.ExpiresAt}))
}

// @Summary Confirm a collection cover upload
// @Tags Collections
// @Produce json
// @Security BearerAuth
// @Param id path string true "Collection ID"
// @Param fileId path string true "File ID"
// @Success 200 {object} httpx.SuccessResponse[collectionResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/collections/{id}/cover/uploads/{fileId}/confirm [post]
func (h *Handler) confirmCoverUpload(c *gin.Context) {
	p, err := h.svc.ConfirmCoverUpload(c.Request.Context(), c.Param("id"), c.Param("fileId"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toResponse(p)))
}

// @Summary Remove a collection cover
// @Tags Collections
// @Security BearerAuth
// @Param id path string true "Collection ID"
// @Success 204
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/collections/{id}/cover [delete]
func (h *Handler) removeCover(c *gin.Context) {
	if err := h.svc.RemoveCover(c.Request.Context(), c.Param("id")); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}
