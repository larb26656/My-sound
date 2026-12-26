package service

// ProductInput is the writable payload for creating or updating a Product.
type ProductInput struct {
	Name        string
	Description string
	PriceCents  int64
}
