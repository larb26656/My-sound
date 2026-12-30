package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/service"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
)

// @Summary Add a ready track to the end of a collection
// @Description A Track in another Collection is rejected with 409 TRACK_IN_ANOTHER_COLLECTION and error.detail.collection {id, name, type} unless move_from_collection_id names that Collection.
// @Tags Collections
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Collection ID"
// @Param request body addTrackRequest true "Track"
// @Success 201 {object} httpx.SuccessResponse[collectionTrackResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Router /api/v1/collections/{id}/tracks [post]
func (h *Handler) addTrack(c *gin.Context) {
	var req addTrackRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	added, err := h.svc.AddTrack(c.Request.Context(), service.AddTrackInput{
		CollectionID: c.Param("id"), TrackID: req.TrackID,
		MoveFromCollectionID: req.MoveFromCollectionID,
	})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, httpx.Success(toTrackResponse(added)))
}

// @Summary Remove a track from a collection without deleting the track
// @Tags Collections
// @Security BearerAuth
// @Param id path string true "Collection ID"
// @Param trackId path string true "Track ID"
// @Success 204
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/collections/{id}/tracks/{trackId} [delete]
func (h *Handler) removeTrack(c *gin.Context) {
	if err := h.svc.RemoveTrack(c.Request.Context(), c.Param("id"), c.Param("trackId")); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}
