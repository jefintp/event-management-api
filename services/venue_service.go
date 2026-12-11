package services

import (
	"context"
	"strings"

	"event-management/ent"
	"event-management/pagination"
	"event-management/repositories"
)

type VenueService interface {
	Create(ctx context.Context, venue *ent.Venue) (*ent.Venue, error)
	GetByID(ctx context.Context, id int) (*ent.Venue, error)
	GetAll(ctx context.Context, params pagination.Params) (pagination.Result[*ent.Venue], error)
	Update(ctx context.Context, id int, venue *ent.Venue) (*ent.Venue, error)
	Delete(ctx context.Context, id int) error
}

type venueService struct {
	repo repositories.VenueRepository
}

func NewVenueService(repo repositories.VenueRepository) VenueService {
	return &venueService{
		repo: repo,
	}
}

// Create venue
func (s *venueService) Create(ctx context.Context, venue *ent.Venue) (*ent.Venue, error) {
	if venue == nil {
		return nil, validationError("venue data is required")
	}
	if strings.TrimSpace(venue.Name) == "" {
		return nil, validationError("venue name is required")
	}

	if strings.TrimSpace(venue.Address) == "" {
		return nil, validationError("venue address is required")
	}

	if venue.MaxCapacity <= 0 {
		return nil, validationError("maximum capacity must be greater than zero")
	}

	result, err := s.repo.Create(ctx, venue)
	if err != nil {
		return nil, repositoryError(err, "", "venue conflicts with existing data")
	}
	return result, nil
}

// Get venue by ID
func (s *venueService) GetByID(ctx context.Context, id int) (*ent.Venue, error) {
	if id <= 0 {
		return nil, validationError("invalid venue ID")
	}

	result, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, repositoryError(err, "venue not found", "")
	}
	return result, nil
}

// Get all venues
func (s *venueService) GetAll(ctx context.Context, params pagination.Params) (pagination.Result[*ent.Venue], error) {
	venues, total, err := s.repo.GetAll(ctx, params)
	if err != nil {
		return pagination.Result[*ent.Venue]{}, internalError(err)
	}

	return pagination.NewResult(venues, total, params), nil
}

// Update venue
func (s *venueService) Update(ctx context.Context, id int, venue *ent.Venue) (*ent.Venue, error) {
	if id <= 0 {
		return nil, validationError("invalid venue ID")
	}
	if venue == nil {
		return nil, validationError("venue data is required")
	}

	if strings.TrimSpace(venue.Name) == "" {
		return nil, validationError("venue name is required")
	}

	if strings.TrimSpace(venue.Address) == "" {
		return nil, validationError("venue address is required")
	}

	if venue.MaxCapacity <= 0 {
		return nil, validationError("maximum capacity must be greater than zero")
	}

	hasOversizedEvents, err := s.repo.HasEventsExceedingCapacity(ctx, id, venue.MaxCapacity)
	if err != nil {
		return nil, internalError(err)
	}
	if hasOversizedEvents {
		return nil, ErrVenueCapacityBelowEvent
	}

	result, err := s.repo.Update(ctx, id, venue)
	if err != nil {
		return nil, repositoryError(err, "venue not found", "venue update conflicts with existing data")
	}
	return result, nil
}

// Delete venue
func (s *venueService) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return validationError("invalid venue ID")
	}

	hasEvents, err := s.repo.HasEvents(ctx, id)
	if err != nil {
		return internalError(err)
	}
	if hasEvents {
		return ErrVenueHasEvents
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return repositoryError(err, "venue not found", "venue cannot be deleted while events are associated")
	}
	return nil
}
