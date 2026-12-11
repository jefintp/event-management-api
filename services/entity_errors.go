package services

import "errors"

var (
	ErrVenueHasEvents                      = errors.New("cannot delete a venue with associated events")
	ErrEventHasBookings                    = errors.New("cannot delete an event with associated bookings")
	ErrAttendeeHasBookings                 = errors.New("cannot delete an attendee with associated bookings")
	ErrEventCapacityBelowConfirmedBookings = errors.New("event capacity cannot be less than the number of confirmed tickets")
	ErrVenueCapacityBelowEvent             = errors.New("venue capacity cannot be less than the capacity of an associated event")
)
