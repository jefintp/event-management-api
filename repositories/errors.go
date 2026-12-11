package repositories

import "errors"

var (
	ErrEventUnavailable       = errors.New("event is no longer bookable or has insufficient tickets available")
	ErrBookingAlreadyCanceled = errors.New("booking is already cancelled")
)
