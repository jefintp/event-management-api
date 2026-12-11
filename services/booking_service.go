package services

import (
	"context"
	"errors"
	"time"

	"event-management/ent"
	"event-management/ent/event"
	"event-management/pagination"
	"event-management/repositories"
)

type BookingService interface {
	Create(ctx context.Context, bookingData *ent.Booking, attendeeID, eventID int) (*ent.Booking, error)
	GetByID(ctx context.Context, id int) (*ent.Booking, error)
	GetAll(ctx context.Context, params pagination.Params) (pagination.Result[*ent.Booking], error)
	GetByAttendee(ctx context.Context, attendeeID int) ([]*ent.Booking, error)
	Cancel(ctx context.Context, id int) error
}

type bookingService struct {
	repo         repositories.BookingRepository
	attendeeRepo repositories.AttendeeRepository
	eventRepo    repositories.EventRepository
}

func NewBookingService(
	repo repositories.BookingRepository,
	attendeeRepo repositories.AttendeeRepository,
	eventRepo repositories.EventRepository,
) BookingService {
	return &bookingService{
		repo:         repo,
		attendeeRepo: attendeeRepo,
		eventRepo:    eventRepo,
	}
}

func (s *bookingService) Create(ctx context.Context, bookingData *ent.Booking, attendeeID, eventID int) (*ent.Booking, error) {
	if attendeeID <= 0 {
		return nil, validationError("valid attendee ID is required")
	}

	if eventID <= 0 {
		return nil, validationError("valid event ID is required")
	}

	if bookingData == nil {
		return nil, validationError("booking data is required")
	}

	if bookingData.NumberOfTickets <= 0 {
		return nil, validationError("number of tickets must be greater than zero")
	}

	if _, err := s.attendeeRepo.GetByID(ctx, attendeeID); err != nil {
		if ent.IsNotFound(err) {
			return nil, notFoundError("attendee not found", err)
		}
		return nil, internalError(err)
	}

	eventData, err := s.eventRepo.GetByID(ctx, eventID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, notFoundError("event not found", err)
		}
		return nil, internalError(err)
	}

	switch eventData.Status {
	case event.StatusCancelled:
		return nil, conflictError("cannot book a cancelled event", nil)
	case event.StatusCompleted:
		return nil, conflictError("cannot book a completed event", nil)
	case event.StatusUpcoming, event.StatusOngoing:
	default:
		return nil, conflictError("event is not available for booking", nil)
	}

	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if eventData.EventDate.UTC().Before(today) {
		return nil, conflictError("cannot book an event in the past", nil)
	}

	if bookingData.NumberOfTickets > eventData.AvailableTickets {
		return nil, conflictError("not enough tickets available", nil)
	}

	result, err := s.repo.Create(ctx, bookingData, attendeeID, eventID)
	if err != nil {
		if errors.Is(err, repositories.ErrEventUnavailable) {
			return nil, conflictError("event is no longer available or has insufficient tickets", err)
		}
		if ent.IsConstraintError(err) {
			return nil, conflictError("booking conflicts with an event or attendee update", err)
		}
		return nil, internalError(err)
	}
	return result, nil
}

func (s *bookingService) GetByID(ctx context.Context, id int) (*ent.Booking, error) {
	if id <= 0 {
		return nil, validationError("invalid booking ID")
	}

	result, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, repositoryError(err, "booking not found", "")
	}
	return result, nil
}

func (s *bookingService) GetAll(ctx context.Context, params pagination.Params) (pagination.Result[*ent.Booking], error) {
	bookings, total, err := s.repo.GetAll(ctx, params)
	if err != nil {
		return pagination.Result[*ent.Booking]{}, internalError(err)
	}

	return pagination.NewResult(bookings, total, params), nil
}

func (s *bookingService) GetByAttendee(ctx context.Context, attendeeID int) ([]*ent.Booking, error) {
	if attendeeID <= 0 {
		return nil, validationError("invalid attendee ID")
	}
	if _, err := s.attendeeRepo.GetByID(ctx, attendeeID); err != nil {
		if ent.IsNotFound(err) {
			return nil, notFoundError("attendee not found", err)
		}
		return nil, internalError(err)
	}

	result, err := s.repo.GetByAttendee(ctx, attendeeID)
	if err != nil {
		return nil, internalError(err)
	}
	return result, nil
}

func (s *bookingService) Cancel(ctx context.Context, id int) error {
	if id <= 0 {
		return validationError("invalid booking ID")
	}

	err := s.repo.Cancel(ctx, id)
	if err == nil {
		return nil
	}
	if errors.Is(err, repositories.ErrBookingAlreadyCanceled) {
		return conflictError("booking is already cancelled", err)
	}
	if ent.IsNotFound(err) {
		return notFoundError("booking not found", err)
	}
	if ent.IsConstraintError(err) {
		return conflictError("booking cancellation conflicts with ticket capacity", err)
	}
	return internalError(err)
}
