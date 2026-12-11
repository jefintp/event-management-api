package repositories

import (
	"context"
	"fmt"
	"time"

	"event-management/ent"
	"event-management/ent/booking"
	"event-management/ent/event"
	"event-management/ent/predicate"
	"event-management/pagination"

	"entgo.io/ent/dialect/sql"
)

type EventRepository interface {
	Create(ctx context.Context, event *ent.Event, venueID int) (*ent.Event, error)
	GetByID(ctx context.Context, id int) (*ent.Event, error)
	GetAll(ctx context.Context, params pagination.Params, search string, eventDate *time.Time, status event.Status) ([]*ent.Event, int, error)
	GetWithAvailableTickets(ctx context.Context, params pagination.Params) ([]*ent.Event, int, error)
	GetAtFullCapacity(ctx context.Context, params pagination.Params) ([]*ent.Event, int, error)
	GetBookingsByEvent(ctx context.Context, id int, params pagination.Params) ([]*ent.Booking, int, error)
	GetTicketTotals(ctx context.Context, params pagination.Params) ([]EventTicketTotal, int, error)
	Update(ctx context.Context, id int, event *ent.Event, venueID int) (*ent.Event, error)
	Delete(ctx context.Context, id int) error
	HasBookings(ctx context.Context, id int) (bool, error)
	ConfirmedTicketsForEvent(ctx context.Context, id int) (int, error)
}

type eventRepository struct {
	client *ent.Client
}

func NewEventRepository(client *ent.Client) EventRepository {
	return &eventRepository{client: client}
}

func (r *eventRepository) Create(ctx context.Context, event *ent.Event, venueID int) (*ent.Event, error) {
	return r.client.Event.Create().
		SetName(event.Name).
		SetDescription(event.Description).
		SetEventDate(event.EventDate).
		SetStartTime(event.StartTime).
		SetEndTime(event.EndTime).
		SetTotalCapacity(event.TotalCapacity).
		SetAvailableTickets(event.AvailableTickets).
		SetStatus(event.Status).
		SetVenueID(venueID).
		Save(ctx)
}

func (r *eventRepository) GetByID(ctx context.Context, id int) (*ent.Event, error) {
	return r.client.Event.Query().
		Where(event.ID(id)).
		WithVenue().
		Only(ctx)
}

func (r *eventRepository) GetAll(ctx context.Context, params pagination.Params, search string, eventDate *time.Time, status event.Status) ([]*ent.Event, int, error) {
	predicates := make([]predicate.Event, 0, 3)
	if search != "" {
		predicates = append(predicates, event.NameContainsFold(search))
	}
	if eventDate != nil {
		predicates = append(predicates,
			event.EventDateGTE(*eventDate),
			event.EventDateLT(eventDate.AddDate(0, 0, 1)),
		)
	}
	if status != "" {
		predicates = append(predicates, event.StatusEQ(status))
	}

	return r.listEvents(ctx, params, predicates...)
}

func (r *eventRepository) GetWithAvailableTickets(ctx context.Context, params pagination.Params) ([]*ent.Event, int, error) {
	return r.listEvents(ctx, params, event.AvailableTicketsGT(0))
}

func (r *eventRepository) GetAtFullCapacity(ctx context.Context, params pagination.Params) ([]*ent.Event, int, error) {
	return r.listEvents(ctx, params, event.AvailableTicketsEQ(0))
}

func (r *eventRepository) listEvents(ctx context.Context, params pagination.Params, predicates ...predicate.Event) ([]*ent.Event, int, error) {
	query := r.client.Event.Query()
	if len(predicates) > 0 {
		query.Where(predicates...)
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	result, err := query.Offset(params.Offset()).Limit(params.Limit).WithVenue().All(ctx)
	if err != nil {
		return nil, 0, err
	}

	return result, total, nil
}

func (r *eventRepository) GetBookingsByEvent(ctx context.Context, id int, params pagination.Params) ([]*ent.Booking, int, error) {
	query := r.client.Event.Query().
		Where(event.ID(id)).
		QueryBookings()
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	bookings, err := query.Order(booking.ByID()).
		Offset(params.Offset()).
		Limit(params.Limit).
		WithAttendee().
		WithEvent().
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	return bookings, total, nil
}

func (r *eventRepository) GetTicketTotals(ctx context.Context, params pagination.Params) ([]EventTicketTotal, int, error) {
	eventQuery := r.client.Event.Query()
	total, err := eventQuery.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	events, err := eventQuery.Order(event.ByID()).
		Offset(params.Offset()).
		Limit(params.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	if len(events) == 0 {
		return []EventTicketTotal{}, total, nil
	}

	eventIDs := make([]int, 0, len(events))
	for _, currentEvent := range events {
		eventIDs = append(eventIDs, currentEvent.ID)
	}

	type ticketAggregate struct {
		EventBookings int `json:"event_bookings"`
		TotalTickets  int `json:"total_tickets_booked"`
	}
	aggregates := make([]ticketAggregate, 0)
	err = r.client.Booking.Query().
		Where(
			booking.StatusEQ(booking.StatusConfirmed),
			booking.HasEventWith(event.IDIn(eventIDs...)),
		).
		GroupBy(booking.EventColumn).
		Aggregate(func(s *sql.Selector) string {
			return sql.As(sql.Sum(s.C(booking.FieldNumberOfTickets)), "total_tickets_booked")
		}).
		Scan(ctx, &aggregates)
	if err != nil {
		return nil, 0, err
	}

	totalsByEvent := make(map[int]int, len(aggregates))
	for _, aggregate := range aggregates {
		totalsByEvent[aggregate.EventBookings] = aggregate.TotalTickets
	}

	result := make([]EventTicketTotal, 0, len(events))
	for _, currentEvent := range events {
		result = append(result, EventTicketTotal{
			EventID:            currentEvent.ID,
			EventName:          currentEvent.Name,
			TotalTicketsBooked: totalsByEvent[currentEvent.ID],
		})
	}
	return result, total, nil
}

func (r *eventRepository) Update(ctx context.Context, id int, event *ent.Event, venueID int) (*ent.Event, error) {
	return r.client.Event.UpdateOneID(id).
		SetName(event.Name).
		SetDescription(event.Description).
		SetEventDate(event.EventDate).
		SetStartTime(event.StartTime).
		SetEndTime(event.EndTime).
		SetTotalCapacity(event.TotalCapacity).
		SetAvailableTickets(event.AvailableTickets).
		SetStatus(event.Status).
		SetVenueID(venueID).
		Save(ctx)
}

func (r *eventRepository) Delete(ctx context.Context, id int) error {
	return r.client.Event.DeleteOneID(id).Exec(ctx)
}

func (r *eventRepository) HasBookings(ctx context.Context, id int) (bool, error) {
	return r.client.Event.Query().
		Where(event.ID(id)).
		QueryBookings().
		Exist(ctx)
}

func (r *eventRepository) ConfirmedTicketsForEvent(ctx context.Context, id int) (int, error) {
	return r.client.Event.Query().
		Where(event.ID(id)).
		QueryBookings().
		Where(booking.StatusEQ(booking.StatusConfirmed)).
		Aggregate(func(s *sql.Selector) string {
			return fmt.Sprintf("COALESCE(SUM(%s), 0)", s.C(booking.FieldNumberOfTickets))
		}).
		Int(ctx)
}
