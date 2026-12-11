package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"event-management/ent"
	eventstatus "event-management/ent/event"
	"event-management/pagination"
	"event-management/repositories"
)

var ErrInvalidEventStatus = errors.New("invalid event status")

type EventService interface {
	Create(ctx context.Context, event *ent.Event, venueID int) (*ent.Event, error)
	GetByID(ctx context.Context, id int) (*ent.Event, error)
	GetAll(ctx context.Context, params pagination.Params, search, date string, status eventstatus.Status) (pagination.Result[*ent.Event], error)
	GetWithAvailableTickets(ctx context.Context, params pagination.Params) (pagination.Result[*ent.Event], error)
	GetAtFullCapacity(ctx context.Context, params pagination.Params) (pagination.Result[*ent.Event], error)
	GetBookingsByEvent(ctx context.Context, id int, params pagination.Params) (pagination.Result[*ent.Booking], error)
	GetTicketTotals(ctx context.Context, params pagination.Params) (pagination.Result[repositories.EventTicketTotal], error)
	Update(ctx context.Context, id int, event *ent.Event, venueID int) (*ent.Event, error)
	Delete(ctx context.Context, id int) error
}

type eventService struct {
	repo      repositories.EventRepository
	venueRepo repositories.VenueRepository
}

func NewEventService(repo repositories.EventRepository, venueRepo repositories.VenueRepository) EventService {
	return &eventService{
		repo:      repo,
		venueRepo: venueRepo,
	}
}

func (s *eventService) validateEvent(ctx context.Context, event *ent.Event, venueID int) error {
	if event == nil {
		return validationError("event data is required")
	}

	if strings.TrimSpace(event.Name) == "" {
		return validationError("event name is required")
	}

	if event.EventDate.IsZero() {
		return validationError("event date is required")
	}

	start, err := time.Parse("15:04", event.StartTime)
	if err != nil {
		return validationError("start time must be in HH:MM format")
	}

	end, err := time.Parse("15:04", event.EndTime)
	if err != nil {
		return validationError("end time must be in HH:MM format")
	}

	if !end.After(start) {
		return validationError("end time must be after start time")
	}

	if event.TotalCapacity <= 0 {
		return validationError("total capacity must be greater than zero")
	}

	if event.AvailableTickets < 0 || event.AvailableTickets > event.TotalCapacity {
		return validationError("available tickets must be between zero and total capacity")
	}

	if venueID <= 0 {
		return validationError("valid venue ID is required")
	}

	switch event.Status {
	case eventstatus.StatusUpcoming, eventstatus.StatusOngoing, eventstatus.StatusCompleted, eventstatus.StatusCancelled:
	default:
		return validationError("event status must be upcoming, ongoing, completed, or cancelled")
	}

	venue, err := s.venueRepo.GetByID(ctx, venueID)
	if err != nil {
		if ent.IsNotFound(err) {
			return notFoundError("venue not found", err)
		}
		return internalError(err)
	}

	if event.TotalCapacity > venue.MaxCapacity {
		return validationError("event capacity cannot exceed venue capacity")
	}

	return nil
}

func (s *eventService) Create(ctx context.Context, event *ent.Event, venueID int) (*ent.Event, error) {
	if err := s.validateEvent(ctx, event, venueID); err != nil {
		return nil, err
	}

	result, err := s.repo.Create(ctx, event, venueID)
	if err != nil {
		return nil, repositoryError(err, "", "event conflicts with existing data")
	}
	return result, nil
}

func (s *eventService) GetByID(ctx context.Context, id int) (*ent.Event, error) {
	if id <= 0 {
		return nil, validationError("invalid event ID")
	}

	result, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, repositoryError(err, "event not found", "")
	}
	return result, nil
}

func (s *eventService) GetAll(ctx context.Context, params pagination.Params, search, date string, status eventstatus.Status) (pagination.Result[*ent.Event], error) {
	var eventDate *time.Time
	if date != "" {
		parsedDate, err := time.Parse("2006-01-02", date)
		if err != nil {
			return pagination.Result[*ent.Event]{}, validationError("date must use YYYY-MM-DD format")
		}
		eventDate = &parsedDate
	}

	switch status {
	case "", eventstatus.StatusUpcoming, eventstatus.StatusOngoing, eventstatus.StatusCompleted, eventstatus.StatusCancelled:
	default:
		return pagination.Result[*ent.Event]{}, ErrInvalidEventStatus
	}

	events, total, err := s.repo.GetAll(ctx, params, search, eventDate, status)
	if err != nil {
		return pagination.Result[*ent.Event]{}, internalError(err)
	}

	return pagination.NewResult(events, total, params), nil
}

func (s *eventService) GetWithAvailableTickets(ctx context.Context, params pagination.Params) (pagination.Result[*ent.Event], error) {
	events, total, err := s.repo.GetWithAvailableTickets(ctx, params)
	if err != nil {
		return pagination.Result[*ent.Event]{}, internalError(err)
	}
	return pagination.NewResult(events, total, params), nil
}

func (s *eventService) GetAtFullCapacity(ctx context.Context, params pagination.Params) (pagination.Result[*ent.Event], error) {
	events, total, err := s.repo.GetAtFullCapacity(ctx, params)
	if err != nil {
		return pagination.Result[*ent.Event]{}, internalError(err)
	}
	return pagination.NewResult(events, total, params), nil
}

func (s *eventService) GetBookingsByEvent(ctx context.Context, id int, params pagination.Params) (pagination.Result[*ent.Booking], error) {
	if id <= 0 {
		return pagination.Result[*ent.Booking]{}, validationError("invalid event ID")
	}
	if _, err := s.GetByID(ctx, id); err != nil {
		return pagination.Result[*ent.Booking]{}, err
	}

	bookings, total, err := s.repo.GetBookingsByEvent(ctx, id, params)
	if err != nil {
		return pagination.Result[*ent.Booking]{}, internalError(err)
	}
	return pagination.NewResult(bookings, total, params), nil
}

func (s *eventService) GetTicketTotals(ctx context.Context, params pagination.Params) (pagination.Result[repositories.EventTicketTotal], error) {
	totals, total, err := s.repo.GetTicketTotals(ctx, params)
	if err != nil {
		return pagination.Result[repositories.EventTicketTotal]{}, internalError(err)
	}
	return pagination.NewResult(totals, total, params), nil
}

func (s *eventService) Update(ctx context.Context, id int, event *ent.Event, venueID int) (*ent.Event, error) {
	if id <= 0 {
		return nil, validationError("invalid event ID")
	}

	if err := s.validateEvent(ctx, event, venueID); err != nil {
		return nil, err
	}

	confirmedTickets, err := s.repo.ConfirmedTicketsForEvent(ctx, id)
	if err != nil {
		return nil, internalError(err)
	}
	if event.TotalCapacity < confirmedTickets {
		return nil, ErrEventCapacityBelowConfirmedBookings
	}

	result, err := s.repo.Update(ctx, id, event, venueID)
	if err != nil {
		return nil, repositoryError(err, "event not found", "event update conflicts with existing data")
	}
	return result, nil
}

func (s *eventService) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return validationError("invalid event ID")
	}

	hasBookings, err := s.repo.HasBookings(ctx, id)
	if err != nil {
		return internalError(err)
	}
	if hasBookings {
		return ErrEventHasBookings
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return repositoryError(err, "event not found", "event cannot be deleted while bookings are associated")
	}
	return nil
}
