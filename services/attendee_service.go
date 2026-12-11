package services

import (
	"context"
	"net/mail"
	"strings"

	"event-management/ent"
	"event-management/pagination"
	"event-management/repositories"
)

type AttendeeService interface {
	Create(ctx context.Context, attendee *ent.Attendee) (*ent.Attendee, error)
	GetByID(ctx context.Context, id int) (*ent.Attendee, error)
	GetAll(ctx context.Context, params pagination.Params) (pagination.Result[*ent.Attendee], error)
	Update(ctx context.Context, id int, attendee *ent.Attendee) (*ent.Attendee, error)
	Delete(ctx context.Context, id int) error
	GetMostTicketBookers(ctx context.Context, params pagination.Params) (pagination.Result[repositories.AttendeeTicketTotal], error)
}

type attendeeService struct {
	repo repositories.AttendeeRepository
}

func NewAttendeeService(repo repositories.AttendeeRepository) AttendeeService {
	return &attendeeService{repo: repo}
}

func (s *attendeeService) validateAttendee(attendee *ent.Attendee) error {
	if attendee == nil {
		return validationError("attendee data is required")
	}
	if strings.TrimSpace(attendee.Name) == "" {
		return validationError("attendee name is required")
	}

	if strings.TrimSpace(attendee.Email) == "" {
		return validationError("email is required")
	}

	if _, err := mail.ParseAddress(attendee.Email); err != nil {
		return validationError("invalid email address")
	}

	if strings.TrimSpace(attendee.PhoneNumber) == "" {
		return validationError("phone number is required")
	}

	return nil
}

func (s *attendeeService) Create(ctx context.Context, attendee *ent.Attendee) (*ent.Attendee, error) {
	if err := s.validateAttendee(attendee); err != nil {
		return nil, err
	}

	result, err := s.repo.Create(ctx, attendee)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, conflictError("email address is already in use", err)
		}
		return nil, internalError(err)
	}
	return result, nil
}

func (s *attendeeService) GetByID(ctx context.Context, id int) (*ent.Attendee, error) {
	if id <= 0 {
		return nil, validationError("invalid attendee ID")
	}

	result, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, repositoryError(err, "attendee not found", "")
	}
	return result, nil
}

func (s *attendeeService) GetAll(ctx context.Context, params pagination.Params) (pagination.Result[*ent.Attendee], error) {
	attendees, total, err := s.repo.GetAll(ctx, params)
	if err != nil {
		return pagination.Result[*ent.Attendee]{}, internalError(err)
	}

	return pagination.NewResult(attendees, total, params), nil
}

func (s *attendeeService) Update(ctx context.Context, id int, attendee *ent.Attendee) (*ent.Attendee, error) {
	if id <= 0 {
		return nil, validationError("invalid attendee ID")
	}

	if err := s.validateAttendee(attendee); err != nil {
		return nil, err
	}

	result, err := s.repo.Update(ctx, id, attendee)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, notFoundError("attendee not found", err)
		}
		if ent.IsConstraintError(err) {
			return nil, conflictError("email address is already in use", err)
		}
		return nil, internalError(err)
	}
	return result, nil
}

func (s *attendeeService) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return validationError("invalid attendee ID")
	}

	hasBookings, err := s.repo.HasBookings(ctx, id)
	if err != nil {
		return internalError(err)
	}
	if hasBookings {
		return ErrAttendeeHasBookings
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return repositoryError(err, "attendee not found", "attendee cannot be deleted while bookings are associated")
	}
	return nil
}

func (s *attendeeService) GetMostTicketBookers(ctx context.Context, params pagination.Params) (pagination.Result[repositories.AttendeeTicketTotal], error) {
	attendees, err := s.repo.GetTicketBookers(ctx)
	if err != nil {
		return pagination.Result[repositories.AttendeeTicketTotal]{}, internalError(err)
	}
	if len(attendees) == 0 {
		return pagination.NewResult(attendees, 0, params), nil
	}

	maxTickets := attendees[0].TotalTicketsBooked
	for _, attendee := range attendees[1:] {
		if attendee.TotalTicketsBooked > maxTickets {
			maxTickets = attendee.TotalTicketsBooked
		}
	}

	topBookers := make([]repositories.AttendeeTicketTotal, 0)
	for _, attendee := range attendees {
		if attendee.TotalTicketsBooked == maxTickets {
			topBookers = append(topBookers, attendee)
		}
	}

	total := len(topBookers)
	start := params.Offset()
	if start >= total {
		return pagination.NewResult([]repositories.AttendeeTicketTotal{}, total, params), nil
	}
	end := total
	if remaining := total - start; params.Limit < remaining {
		end = start + params.Limit
	}
	return pagination.NewResult(topBookers[start:end], total, params), nil
}
