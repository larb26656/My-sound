package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/service"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
)

// @Summary Reorder collection tracks manually
// @Description track_ids must list every Track in the Collection exactly once; otherwise the request is rejected with 409 CONFLICT. Added times are kept.
// @Tags Collections
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Collection ID"
// @Param request body reorderTracksRequest true "Complete track order"
// @Success 200 {object} httpx.SuccessResponse[collectionDetailResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Router /api/v1/collections/{id}/track-order [put]
func (h *Handler) reorderTracks(c *gin.Context) {
	var req reorderTracksRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	detail, err := h.svc.ReorderTracks(c.Request.Context(), service.ReorderTracksInput{
		CollectionID: c.Param("id"), TrackIDs: *req.TrackIDs,
	})
	if err != nil {
		_ = c.Error(err)
		return
	}
	page, next, err := h.svc.PaginateDetail(detail, service.TrackSort{}, "", 10)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.SuccessWithMeta(toDetailResponse(page), httpx.CursorMeta{NextCursor: next, PageSize: 10}))
}
