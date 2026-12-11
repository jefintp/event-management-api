package services

import (
	"errors"

	"event-management/ent"
)

type ErrorKind uint8

const (
	ErrorValidation ErrorKind = iota
	ErrorNotFound
	ErrorConflict
	ErrorInternal
)

type ServiceError struct {
	Kind    ErrorKind
	Message string
	Cause   error
}

func (e *ServiceError) Error() string {
	return e.Message
}

func (e *ServiceError) Unwrap() error {
	return e.Cause
}

func validationError(message string) error {
	return &ServiceError{Kind: ErrorValidation, Message: message}
}

func notFoundError(message string, cause error) error {
	return &ServiceError{Kind: ErrorNotFound, Message: message, Cause: cause}
}

func conflictError(message string, cause error) error {
	return &ServiceError{Kind: ErrorConflict, Message: message, Cause: cause}
}

func internalError(cause error) error {
	return &ServiceError{Kind: ErrorInternal, Message: "Internal server error", Cause: cause}
}

func repositoryError(err error, notFoundMessage, conflictMessage string) error {
	switch {
	case ent.IsNotFound(err):
		if notFoundMessage == "" {
			notFoundMessage = "Requested resource was not found"
		}
		return notFoundError(notFoundMessage, err)
	case ent.IsConstraintError(err):
		if conflictMessage == "" {
			conflictMessage = "Request conflicts with existing data"
		}
		return conflictError(conflictMessage, err)
	default:
		return internalError(err)
	}
}

func ErrorCause(err error) error {
	var serviceErr *ServiceError
	if errors.As(err, &serviceErr) && serviceErr.Cause != nil {
		return serviceErr.Cause
	}
	return err
}

func ErrorKindOf(err error) ErrorKind {
	var serviceErr *ServiceError
	if errors.As(err, &serviceErr) {
		return serviceErr.Kind
	}

	switch {
	case errors.Is(err, ErrInvalidEventStatus):
		return ErrorValidation
	case errors.Is(err, ErrVenueHasEvents),
		errors.Is(err, ErrEventHasBookings),
		errors.Is(err, ErrAttendeeHasBookings),
		errors.Is(err, ErrEventCapacityBelowConfirmedBookings),
		errors.Is(err, ErrVenueCapacityBelowEvent):
		return ErrorConflict
	case ent.IsNotFound(err):
		return ErrorNotFound
	case ent.IsConstraintError(err):
		return ErrorConflict
	default:
		return ErrorInternal
	}
}

func PublicErrorMessage(err error) string {
	var serviceErr *ServiceError
	if errors.As(err, &serviceErr) {
		return serviceErr.Message
	}

	switch {
	case errors.Is(err, ErrInvalidEventStatus),
		errors.Is(err, ErrVenueHasEvents),
		errors.Is(err, ErrEventHasBookings),
		errors.Is(err, ErrAttendeeHasBookings),
		errors.Is(err, ErrEventCapacityBelowConfirmedBookings),
		errors.Is(err, ErrVenueCapacityBelowEvent):
		return err.Error()
	case ent.IsNotFound(err):
		return "Requested resource was not found"
	case ent.IsConstraintError(err):
		return "Request conflicts with existing data"
	default:
		return "Internal server error"
	}
}
