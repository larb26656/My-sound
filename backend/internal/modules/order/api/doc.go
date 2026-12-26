// Package api is the public surface of order for other modules.
//
// Orders are consumed through HTTP and bootstrap wiring today. Keep this
// package so the module has an explicit public boundary if other modules
// need Order operations later.
package api
