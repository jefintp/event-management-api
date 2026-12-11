package repositories

import (
	"context"
	stdsql "database/sql"
	"errors"
	"fmt"
	"time"

	"event-management/ent"
	"event-management/ent/attendee"
	"event-management/ent/booking"
	"event-management/ent/event"
	"event-management/pagination"
)

type BookingRepository interface {
	Create(ctx context.Context, bookingData *ent.Booking, attendeeID, eventID int) (*ent.Booking, error)
	GetByID(ctx context.Context, id int) (*ent.Booking, error)
	GetAll(ctx context.Context, params pagination.Params) ([]*ent.Booking, int, error)
	GetByAttendee(ctx context.Context, attendeeID int) ([]*ent.Booking, error)
	Cancel(ctx context.Context, id int) error
}

type bookingRepository struct {
	client *ent.Client
}

func NewBookingRepository(client *ent.Client) BookingRepository {
	return &bookingRepository{client: client}
}

// Create booking using a transaction
func (r *bookingRepository) Create(ctx context.Context, bookingData *ent.Booking, attendeeID, eventID int) (*ent.Booking, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, err
	}

	rollback := func(cause error) error {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			return errors.Join(cause, fmt.Errorf("rollback booking transaction: %w", rollbackErr))
		}
		return cause
	}

	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	// Atomically check and reduce available tickets.
	updated, err := tx.Event.Update().
		Where(
			event.ID(eventID),
			event.AvailableTicketsGTE(bookingData.NumberOfTickets),
			event.StatusIn(event.StatusUpcoming, event.StatusOngoing),
			event.EventDateGTE(today),
		).
		AddAvailableTickets(-bookingData.NumberOfTickets).
		Save(ctx)

	if err != nil {
		return nil, rollback(err)
	}

	if updated == 0 {
		return nil, rollback(ErrEventUnavailable)
	}

	// Create the booking.
	result, err := tx.Booking.Create().
		SetNumberOfTickets(bookingData.NumberOfTickets).
		SetAttendeeID(attendeeID).
		SetEventID(eventID).
		Save(ctx)

	if err != nil {
		return nil, rollback(err)
	}

	// Commit both operations together.
	if err := tx.Commit(); err != nil {
		return nil, rollback(err)
	}

	return result, nil
}

func (r *bookingRepository) GetByID(ctx context.Context, id int) (*ent.Booking, error) {
	return r.client.Booking.Query().
		Where(booking.ID(id)).
		WithAttendee().
		WithEvent().
		Only(ctx)
}

func (r *bookingRepository) GetAll(ctx context.Context, params pagination.Params) ([]*ent.Booking, int, error) {
	query := r.client.Booking.Query()
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	result, err := query.Offset(params.Offset()).Limit(params.Limit).
		WithAttendee().
		WithEvent().
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	return result, total, nil
}

func (r *bookingRepository) GetByAttendee(ctx context.Context, attendeeID int) ([]*ent.Booking, error) {
	return r.client.Booking.Query().
		Where(booking.HasAttendeeWith(
			attendee.ID(attendeeID),
		)).
		WithEvent().
		All(ctx)
}

func (r *bookingRepository) Cancel(ctx context.Context, id int) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	rollback := func(cause error) error {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, stdsql.ErrTxDone) {
			return errors.Join(cause, fmt.Errorf("rollback booking cancellation transaction: %w", rollbackErr))
		}
		return cause
	}

	bookingData, err := tx.Booking.Query().
		Where(booking.ID(id)).
		WithEvent().
		Only(ctx)

	if err != nil {
		return rollback(err)
	}

	// Atomically mark the booking as cancelled.
	updated, err := tx.Booking.Update().
		Where(
			booking.ID(id),
			booking.StatusEQ(booking.StatusConfirmed),
		).
		SetStatus(booking.StatusCancelled).
		Save(ctx)

	if err != nil {
		return rollback(err)
	}

	if updated == 0 {
		return rollback(ErrBookingAlreadyCanceled)
	}

	// Restore the tickets to the event.
	_, err = tx.Event.UpdateOneID(bookingData.Edges.Event.ID).
		AddAvailableTickets(bookingData.NumberOfTickets).
		Save(ctx)

	if err != nil {
		return rollback(err)
	}

	if err := tx.Commit(); err != nil {
		return rollback(err)
	}
	return nil
}
