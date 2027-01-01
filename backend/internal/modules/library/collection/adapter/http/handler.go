package http

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/service"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
)

type Handler struct{ svc *service.Service }

func NewHandler(svc *service.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("", h.create)
	r.GET("", h.list)
	r.GET("/:id", h.get)
	r.PATCH("/:id", h.edit)
	r.DELETE("/:id", h.delete)
	r.POST("/:id/cover/uploads", h.startCoverUpload)
	r.POST("/:id/cover/uploads/:fileId/confirm", h.confirmCoverUpload)
	r.DELETE("/:id/cover", h.removeCover)
	r.PUT("/:id/track-order", h.reorderTracks)
	r.POST("/:id/tracks", h.addTrack)
	r.DELETE("/:id/tracks/:trackId", h.removeTrack)
}

// @Summary Create collection
// @Tags Collections
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body createCollectionRequest true "Collection"
// @Success 201 {object} httpx.SuccessResponse[collectionResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Router /api/v1/collections [post]
func (h *Handler) create(c *gin.Context) {
	var req createCollectionRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	view, err := h.svc.CreateView(c.Request.Context(), service.CreateCollectionInput{
		Name: req.Name, Description: req.Description, Type: req.Type,
	})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, httpx.Success(toResponse(view)))
}

// @Summary Edit collection
// @Description Omitted fields are kept. Membership, manual order, and added times are unchanged.
// @Tags Collections
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Collection ID"
// @Param request body editCollectionRequest true "Collection changes"
// @Success 200 {object} httpx.SuccessResponse[collectionResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/collections/{id} [patch]
func (h *Handler) edit(c *gin.Context) {
	var req editCollectionRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	input := service.EditCollectionInput{
		CollectionID: c.Param("id"), Name: req.Name, Type: req.Type,
		SetDescription: req.Description != nil,
	}
	if input.SetDescription {
		if err := json.Unmarshal(req.Description, &input.Description); err != nil {
			_ = c.Error(apperr.InvalidInput.New("Description must be a string or null"))
			return
		}
	}
	view, err := h.svc.EditView(c.Request.Context(), input)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toResponse(view)))
}

// @Summary Delete collection without deleting its tracks
// @Tags Collections
// @Security BearerAuth
// @Param id path string true "Collection ID"
// @Success 204
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/collections/{id} [delete]
func (h *Handler) delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("id")); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary Get collection with its tracks
// @Description Tracks are in manual order unless a sort is given. Sorts apply in the priority titleSort, addedAtSort, durationSort, followed by Track ID ascending. Titles compare case-insensitively. Sorting does not change the manual order.
// @Tags Collections
// @Produce json
// @Security BearerAuth
// @Param id path string true "Collection ID"
// @Param titleSort query string false "Sort tracks by title" Enums(asc, desc)
// @Param addedAtSort query string false "Sort tracks by the time they were added to the collection" Enums(asc, desc)
// @Param durationSort query string false "Sort tracks by duration" Enums(asc, desc)
// @Param cursor query string false "Cursor from the previous page"
// @Param pageSize query int false "Page size (1-100, default 10)"
// @Success 200 {object} httpx.SuccessResponse[collectionDetailResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/collections/{id} [get]
func (h *Handler) get(c *gin.Context) {
	query := collectionDetailQuery{PageSize: 10}
	if !httpx.BindQuery(c, &query) {
		return
	}
	detail, next, err := h.svc.GetDetailPage(c.Request.Context(), c.Param("id"), service.TrackSort{
		TitleSort: query.TitleSort, AddedAtSort: query.AddedAtSort, DurationSort: query.DurationSort,
	}, query.Cursor, query.PageSize)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.SuccessWithMeta(toDetailResponse(detail), httpx.CursorMeta{NextCursor: next, PageSize: query.PageSize}))
}

// @Summary List collections
// @Tags Collections
// @Produce json
// @Security BearerAuth
// @Param cursor query string false "Cursor from the previous page"
// @Param pageSize query int false "Page size (1-100, default 10)"
// @Success 200 {object} httpx.SuccessResponse[[]collectionResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Router /api/v1/collections [get]
func (h *Handler) list(c *gin.Context) {
	req := httpx.NewCursorPageOption()
	if !httpx.BindQuery(c, &req) {
		return
	}
	views, next, err := h.svc.ListViews(c.Request.Context(), req.Cursor, req.PageSize)
	if err != nil {
		_ = c.Error(err)
		return
	}
	out := make([]collectionResponse, 0, len(views))
	for _, view := range views {
		out = append(out, toResponse(view))
	}
	c.JSON(http.StatusOK, httpx.Cursor(out, req.PageSize, next))
}
