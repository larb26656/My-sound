package http

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/larb26656/My-sound/backend/internal/modules/collection/service"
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
	collection, err := h.svc.Create(c.Request.Context(), service.CreateCollectionInput{
		Name: req.Name, Description: req.Description, Type: req.Type,
	})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, httpx.Success(toResponse(collection)))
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
	collection, err := h.svc.Edit(c.Request.Context(), input)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toResponse(collection)))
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
// @Tags Collections
// @Produce json
// @Security BearerAuth
// @Param id path string true "Collection ID"
// @Success 200 {object} httpx.SuccessResponse[collectionDetailResponse]
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/collections/{id} [get]
func (h *Handler) get(c *gin.Context) {
	detail, err := h.svc.GetDetail(c.Request.Context(), c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toDetailResponse(detail)))
}

// @Summary List collections
// @Tags Collections
// @Produce json
// @Security BearerAuth
// @Success 200 {object} httpx.SuccessResponse[[]collectionResponse]
// @Router /api/v1/collections [get]
func (h *Handler) list(c *gin.Context) {
	collections, err := h.svc.List(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}
	out := make([]collectionResponse, 0, len(collections))
	for _, collection := range collections {
		out = append(out, toResponse(collection))
	}
	c.JSON(http.StatusOK, httpx.Success(out))
}
