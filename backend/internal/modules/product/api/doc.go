// Package api is the public surface of product for other modules.
//
// Orders snapshot Product data through Reader. Keep this package the only
// cross-module dependency target so the product module can evolve its
// persistence and application logic behind the boundary.
package api
