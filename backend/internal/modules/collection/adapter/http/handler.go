package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/larb26656/My-sound/backend/internal/modules/collection/service"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
)

type Handler struct{ svc *service.Service }

func NewHandler(svc *service.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("", h.create)
	r.GET("", h.list)
	r.GET("/:id", h.get)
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
