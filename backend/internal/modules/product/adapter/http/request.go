package http

type productRequest struct {
	Name        string `json:"name" binding:"required,max=200"`
	Description string `json:"description"`
	PriceCents  int64  `json:"price_cents" binding:"min=0"`
}
