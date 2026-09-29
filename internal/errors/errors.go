package errors

import "errors"

var (
	ErrInvalidToken   = errors.New("invalid org token")
	ErrNoNearbyHouses = errors.New("nearby houses are not found")
)
