package repositories

import (
	"context"
	"sort"

	"entgo.io/ent/dialect/sql"
	"event-management/ent"
	"event-management/ent/attendee"
	"event-management/ent/booking"
	"event-management/pagination"
)

type AttendeeRepository interface {
	Create(ctx context.Context, attendee *ent.Attendee) (*ent.Attendee, error)
	GetByID(ctx context.Context, id int) (*ent.Attendee, error)
	GetAll(ctx context.Context, params pagination.Params) ([]*ent.Attendee, int, error)
	Update(ctx context.Context, id int, attendee *ent.Attendee) (*ent.Attendee, error)
	Delete(ctx context.Context, id int) error
	HasBookings(ctx context.Context, id int) (bool, error)
	GetTicketBookers(ctx context.Context) ([]AttendeeTicketTotal, error)
}

type attendeeRepository struct {
	client *ent.Client
}

func NewAttendeeRepository(client *ent.Client) AttendeeRepository {
	return &attendeeRepository{client: client}
}

func (r *attendeeRepository) Create(ctx context.Context, attendee *ent.Attendee) (*ent.Attendee, error) {
	return r.client.Attendee.Create().
		SetName(attendee.Name).
		SetEmail(attendee.Email).
		SetPhoneNumber(attendee.PhoneNumber).
		Save(ctx)
}

func (r *attendeeRepository) GetByID(ctx context.Context, id int) (*ent.Attendee, error) {
	return r.client.Attendee.Get(ctx, id)
}

func (r *attendeeRepository) GetAll(ctx context.Context, params pagination.Params) ([]*ent.Attendee, int, error) {
	query := r.client.Attendee.Query()
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	result, err := query.Offset(params.Offset()).Limit(params.Limit).All(ctx)
	if err != nil {
		return nil, 0, err
	}

	return result, total, nil
}

func (r *attendeeRepository) Update(ctx context.Context, id int, attendee *ent.Attendee) (*ent.Attendee, error) {
	return r.client.Attendee.UpdateOneID(id).
		SetName(attendee.Name).
		SetEmail(attendee.Email).
		SetPhoneNumber(attendee.PhoneNumber).
		Save(ctx)
}

func (r *attendeeRepository) Delete(ctx context.Context, id int) error {
	return r.client.Attendee.DeleteOneID(id).Exec(ctx)
}

func (r *attendeeRepository) HasBookings(ctx context.Context, id int) (bool, error) {
	return r.client.Attendee.Query().
		Where(attendee.ID(id)).
		QueryBookings().
		Exist(ctx)
}

func (r *attendeeRepository) GetTicketBookers(ctx context.Context) ([]AttendeeTicketTotal, error) {
	type ticketAggregate struct {
		AttendeeBookings int `json:"attendee_bookings"`
		TotalTickets     int `json:"total_tickets_booked"`
	}
	aggregates := make([]ticketAggregate, 0)
	err := r.client.Booking.Query().
		Where(booking.StatusEQ(booking.StatusConfirmed)).
		GroupBy(booking.AttendeeColumn).
		Aggregate(func(s *sql.Selector) string {
			return sql.As(sql.Sum(s.C(booking.FieldNumberOfTickets)), "total_tickets_booked")
		}).
		Scan(ctx, &aggregates)
	if err != nil {
		return nil, err
	}
	if len(aggregates) == 0 {
		return []AttendeeTicketTotal{}, nil
	}

	totalsByAttendee := make(map[int]int)
	attendeeIDs := make([]int, 0, len(aggregates))
	for _, aggregate := range aggregates {
		totalsByAttendee[aggregate.AttendeeBookings] = aggregate.TotalTickets
		attendeeIDs = append(attendeeIDs, aggregate.AttendeeBookings)
	}
	sort.Ints(attendeeIDs)

	attendees, err := r.client.Attendee.Query().
		Where(attendee.IDIn(attendeeIDs...)).
		Order(attendee.ByID()).
		All(ctx)
	if err != nil {
		return nil, err
	}

	results := make([]AttendeeTicketTotal, 0, len(attendees))
	for _, currentAttendee := range attendees {
		results = append(results, AttendeeTicketTotal{
			AttendeeID:         currentAttendee.ID,
			Name:               currentAttendee.Name,
			TotalTicketsBooked: totalsByAttendee[currentAttendee.ID],
		})
	}

	return results, nil
}
