package repositories

import (
	"context"

	"event-management/ent"
	"event-management/ent/event"
	"event-management/ent/venue"
	"event-management/pagination"
)

type VenueRepository interface {
	Create(ctx context.Context, venue *ent.Venue) (*ent.Venue, error)
	GetByID(ctx context.Context, id int) (*ent.Venue, error)
	GetAll(ctx context.Context, params pagination.Params) ([]*ent.Venue, int, error)
	Update(ctx context.Context, id int, venue *ent.Venue) (*ent.Venue, error)
	Delete(ctx context.Context, id int) error
	HasEvents(ctx context.Context, id int) (bool, error)
	HasEventsExceedingCapacity(ctx context.Context, id, capacity int) (bool, error)
}

type venueRepository struct {
	client *ent.Client
}

func NewVenueRepository(client *ent.Client) VenueRepository {
	return &venueRepository{
		client: client,
	}
}

// Create venue
func (r *venueRepository) Create(ctx context.Context, venue *ent.Venue) (*ent.Venue, error) {
	return r.client.Venue.
		Create().
		SetName(venue.Name).
		SetAddress(venue.Address).
		SetMaxCapacity(venue.MaxCapacity).
		Save(ctx)
}

// Get venue by ID
func (r *venueRepository) GetByID(ctx context.Context, id int) (*ent.Venue, error) {
	return r.client.Venue.
		Get(ctx, id)
}

// Get all venues
func (r *venueRepository) GetAll(ctx context.Context, params pagination.Params) ([]*ent.Venue, int, error) {
	query := r.client.Venue.Query()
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

// Update venue
func (r *venueRepository) Update(ctx context.Context, id int, venue *ent.Venue) (*ent.Venue, error) {
	return r.client.Venue.
		UpdateOneID(id).
		SetName(venue.Name).
		SetAddress(venue.Address).
		SetMaxCapacity(venue.MaxCapacity).
		Save(ctx)
}

// Delete venue
func (r *venueRepository) Delete(ctx context.Context, id int) error {
	return r.client.Venue.
		DeleteOneID(id).
		Exec(ctx)
}

func (r *venueRepository) HasEvents(ctx context.Context, id int) (bool, error) {
	return r.client.Venue.Query().
		Where(venue.ID(id)).
		QueryEvents().
		Exist(ctx)
}

func (r *venueRepository) HasEventsExceedingCapacity(ctx context.Context, id, capacity int) (bool, error) {
	return r.client.Venue.Query().
		Where(venue.ID(id)).
		QueryEvents().
		Where(event.TotalCapacityGT(capacity)).
		Exist(ctx)
}
