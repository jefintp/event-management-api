package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"event-management/ent"
	"event-management/ent/attendee"
	"event-management/ent/booking"
	"event-management/ent/event"
	"event-management/ent/venue"
	"event-management/handlers"
	"event-management/repositories"
	"event-management/routes"
	"event-management/services"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

type apiTestFixture struct {
	router      http.Handler
	client      *ent.Client
	bookingRepo repositories.BookingRepository
}

type venueRequest struct {
	Name        string `json:"name"`
	Address     string `json:"address"`
	MaxCapacity int    `json:"max_capacity"`
}

type attendeeRequest struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	PhoneNumber string `json:"phone_number"`
}

type eventRequest struct {
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	EventDate        time.Time `json:"event_date"`
	StartTime        string    `json:"start_time"`
	EndTime          string    `json:"end_time"`
	TotalCapacity    int       `json:"total_capacity"`
	AvailableTickets int       `json:"available_tickets"`
	Status           string    `json:"status"`
	VenueID          int       `json:"venue_id"`
}

type bookingRequest struct {
	AttendeeID      int `json:"attendee_id"`
	EventID         int `json:"event_id"`
	NumberOfTickets int `json:"number_of_tickets"`
}

func TestAPIIntegration(t *testing.T) {
	fixture := newAPITestFixture(t)
	router := fixture.router

	t.Run("venue validation and CRUD", func(t *testing.T) {
		assertStatus(t, requestRaw(router, http.MethodPost, "/api/venues", []byte(`{"name":`)), http.StatusBadRequest)
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/venues", map[string]any{
			"name": "Typed venue", "address": "One Street", "max_capacity": "large",
		}), http.StatusBadRequest)
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/venues", venueRequest{}), http.StatusBadRequest)
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/venues", venueRequest{
			Name: "Negative venue", Address: "One Street", MaxCapacity: -1,
		}), http.StatusBadRequest)

		created := requestJSON(router, http.MethodPost, "/api/venues", venueRequest{
			Name: "Main venue", Address: "One Street", MaxCapacity: 50,
		})
		assertStatus(t, created, http.StatusCreated)
		venueID := responseID(t, created)

		updated := requestJSON(router, http.MethodPut, fmt.Sprintf("/api/venues/%d", venueID), venueRequest{
			Name: "Updated venue", Address: "Two Street", MaxCapacity: 60,
		})
		assertStatus(t, updated, http.StatusOK)
		assertStatus(t, requestRaw(router, http.MethodGet, "/api/venues/99999999", nil), http.StatusNotFound)

		venueList := requestRaw(router, http.MethodGet, "/api/venues?page=1&limit=1", nil)
		assertStatus(t, venueList, http.StatusOK)
		assertPaginatedList(t, venueList, 1, 1)

		spare := requestJSON(router, http.MethodPost, "/api/venues", venueRequest{
			Name: "Spare venue", Address: "Three Street", MaxCapacity: 10,
		})
		assertStatus(t, spare, http.StatusCreated)
		assertStatus(t, requestRaw(router, http.MethodDelete, fmt.Sprintf("/api/venues/%d", responseID(t, spare)), nil), http.StatusOK)
	})

	t.Run("attendee validation and CRUD", func(t *testing.T) {
		assertStatus(t, requestRaw(router, http.MethodPost, "/api/attendees", []byte(`{"name":`)), http.StatusBadRequest)
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/attendees", map[string]any{
			"name": "Wrong type", "email": 12, "phone_number": "555",
		}), http.StatusBadRequest)
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/attendees", attendeeRequest{}), http.StatusBadRequest)
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/attendees", attendeeRequest{
			Name: "Invalid email", Email: "not-an-email", PhoneNumber: "555",
		}), http.StatusBadRequest)

		created := requestJSON(router, http.MethodPost, "/api/attendees", attendeeRequest{
			Name: "Avery Attendee", Email: "avery@example.test", PhoneNumber: "555-0101",
		})
		assertStatus(t, created, http.StatusCreated)
		attendeeID := responseID(t, created)

		duplicate := requestJSON(router, http.MethodPost, "/api/attendees", attendeeRequest{
			Name: "Another Avery", Email: "avery@example.test", PhoneNumber: "555-0102",
		})
		assertStatus(t, duplicate, http.StatusConflict)

		updated := requestJSON(router, http.MethodPut, fmt.Sprintf("/api/attendees/%d", attendeeID), attendeeRequest{
			Name: "Avery Updated", Email: "avery@example.test", PhoneNumber: "555-0103",
		})
		assertStatus(t, updated, http.StatusOK)
		assertStatus(t, requestRaw(router, http.MethodGet, "/api/attendees/99999999", nil), http.StatusNotFound)

		attendeeList := requestRaw(router, http.MethodGet, "/api/attendees?page=1&limit=1", nil)
		assertStatus(t, attendeeList, http.StatusOK)
		assertPaginatedList(t, attendeeList, 1, 1)

		emptyAttendee := requestJSON(router, http.MethodPost, "/api/attendees", attendeeRequest{
			Name: "Unbooked attendee", Email: "unbooked@example.test", PhoneNumber: "555-0104",
		})
		assertStatus(t, emptyAttendee, http.StatusCreated)
		assertStatus(t, requestRaw(router, http.MethodDelete, fmt.Sprintf("/api/attendees/%d", responseID(t, emptyAttendee)), nil), http.StatusOK)
	})

	t.Run("event validation, filtering and pagination", func(t *testing.T) {
		venueID := findIDByName(t, fixture.client, "Updated venue")
		futureDate := time.Now().UTC().AddDate(0, 0, 10).Truncate(24 * time.Hour)

		assertStatus(t, requestRaw(router, http.MethodPost, "/api/events", []byte(`{"name":`)), http.StatusBadRequest)
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/events", map[string]any{
			"name": "Wrong type", "event_date": futureDate.Format(time.RFC3339), "start_time": "10:00",
			"end_time": "11:00", "total_capacity": "ten", "available_tickets": 10,
			"status": "upcoming", "venue_id": venueID,
		}), http.StatusBadRequest)

		invalidDate := map[string]any{
			"name": "Invalid date", "event_date": "not-a-date", "start_time": "10:00",
			"end_time": "11:00", "total_capacity": 10, "available_tickets": 10,
			"status": "upcoming", "venue_id": venueID,
		}
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/events", invalidDate), http.StatusBadRequest)

		invalidTime := newEventRequest("Invalid time", futureDate, venueID, 10, 10, "upcoming")
		invalidTime.StartTime = "not-a-time"
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/events", invalidTime), http.StatusBadRequest)
		invalidTime = newEventRequest("Invalid time order", futureDate, venueID, 10, 10, "upcoming")
		invalidTime.EndTime = "09:00"
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/events", invalidTime), http.StatusBadRequest)

		missingName := newEventRequest("", futureDate, venueID, 10, 10, "upcoming")
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/events", missingName), http.StatusBadRequest)
		invalidStatus := newEventRequest("Invalid status", futureDate, venueID, 10, 10, "unknown")
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/events", invalidStatus), http.StatusBadRequest)
		invalidVenue := newEventRequest("Missing venue", futureDate, 99999999, 10, 10, "upcoming")
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/events", invalidVenue), http.StatusNotFound)
		overCapacity := newEventRequest("Oversized event", futureDate, venueID, 61, 61, "upcoming")
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/events", overCapacity), http.StatusBadRequest)

		created := requestJSON(router, http.MethodPost, "/api/events", newEventRequest("Tech Summit", futureDate, venueID, 12, 12, "upcoming"))
		assertStatus(t, created, http.StatusCreated)
		eventID := responseID(t, created)

		second := requestJSON(router, http.MethodPost, "/api/events", newEventRequest("Tech Expo", futureDate, venueID, 12, 12, "upcoming"))
		assertStatus(t, second, http.StatusCreated)

		availableEvents := requestRaw(router, http.MethodGet, "/api/events/available?page=1&limit=10", nil)
		assertStatus(t, availableEvents, http.StatusOK)
		assertEventListTotal(t, availableEvents, 2)

		update := newEventRequest("Tech Summit Updated", futureDate, venueID, 12, 12, "upcoming")
		assertStatus(t, requestJSON(router, http.MethodPut, fmt.Sprintf("/api/events/%d", eventID), update), http.StatusOK)
		assertStatus(t, requestRaw(router, http.MethodGet, "/api/events/99999999", nil), http.StatusNotFound)

		date := futureDate.Format("2006-01-02")
		firstPage := requestRaw(router, http.MethodGet, "/api/events?search=TECH&date="+date+"&status=upcoming&page=1&limit=1", nil)
		assertStatus(t, firstPage, http.StatusOK)
		var pageOne struct {
			Data       []json.RawMessage `json:"data"`
			Pagination struct {
				Page       int `json:"page"`
				Limit      int `json:"limit"`
				Total      int `json:"total"`
				TotalPages int `json:"total_pages"`
			} `json:"pagination"`
		}
		decodeJSON(t, firstPage, &pageOne)
		if len(pageOne.Data) != 1 || pageOne.Pagination.Total != 2 || pageOne.Pagination.TotalPages != 2 {
			t.Fatalf("unexpected first event page: %+v", pageOne)
		}
		assertEventListTotal(t, requestRaw(router, http.MethodGet, "/api/events?date="+date, nil), 2)
		assertEventListTotal(t, requestRaw(router, http.MethodGet, "/api/events?status=upcoming", nil), 2)
		allEvents := requestRaw(router, http.MethodGet, "/api/events", nil)
		assertEventListTotal(t, allEvents, 2)
		var defaultPage struct {
			Pagination struct {
				Page  int `json:"page"`
				Limit int `json:"limit"`
			} `json:"pagination"`
		}
		decodeJSON(t, allEvents, &defaultPage)
		if defaultPage.Pagination.Page != 1 || defaultPage.Pagination.Limit != 10 {
			t.Fatalf("unexpected default event pagination: %+v", defaultPage.Pagination)
		}

		secondPage := requestRaw(router, http.MethodGet, "/api/events?search=tech&date="+date+"&status=upcoming&page=2&limit=1", nil)
		assertStatus(t, secondPage, http.StatusOK)
		var pageTwo struct {
			Data []json.RawMessage `json:"data"`
		}
		decodeJSON(t, secondPage, &pageTwo)
		if len(pageTwo.Data) != 1 {
			t.Fatalf("expected one event on page two, got %d", len(pageTwo.Data))
		}

		empty := requestRaw(router, http.MethodGet, "/api/events?search=no-matching-event", nil)
		assertStatus(t, empty, http.StatusOK)
		var emptyResponse struct {
			Data []json.RawMessage `json:"data"`
		}
		decodeJSON(t, empty, &emptyResponse)
		if emptyResponse.Data == nil || len(emptyResponse.Data) != 0 {
			t.Fatalf("expected an empty data array, got %s", empty.Body.String())
		}

		assertStatus(t, requestRaw(router, http.MethodGet, "/api/events?date=invalid", nil), http.StatusBadRequest)
		assertStatus(t, requestRaw(router, http.MethodGet, "/api/events?status=invalid", nil), http.StatusBadRequest)
		assertStatus(t, requestRaw(router, http.MethodGet, "/api/events?page=0", nil), http.StatusBadRequest)

		// Deleting an unbooked event remains supported.
		assertStatus(t, requestRaw(router, http.MethodDelete, fmt.Sprintf("/api/events/%d", responseID(t, second)), nil), http.StatusOK)

		soldOut := requestJSON(router, http.MethodPost, "/api/events", newEventRequest("Sold out event", futureDate, venueID, 2, 0, "upcoming"))
		assertStatus(t, soldOut, http.StatusCreated)
		soldOutEvents := requestRaw(router, http.MethodGet, "/api/events/full-capacity?page=1&limit=10", nil)
		assertStatus(t, soldOutEvents, http.StatusOK)
		assertEventListTotal(t, soldOutEvents, 1)
	})

	t.Run("booking validations, relationships and rollback", func(t *testing.T) {
		venueID := findIDByName(t, fixture.client, "Updated venue")
		attendeeID := findIDByEmail(t, fixture.client, "avery@example.test")
		futureDate := time.Now().UTC().AddDate(0, 0, 10).Truncate(24 * time.Hour)
		eventID := findIDByName(t, fixture.client, "Tech Summit Updated")

		assertStatus(t, requestRaw(router, http.MethodPost, "/api/bookings", []byte(`{"attendee_id":`)), http.StatusBadRequest)
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/bookings", bookingRequest{}), http.StatusBadRequest)
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/bookings", map[string]any{
			"attendee_id": attendeeID, "event_id": eventID, "number_of_tickets": "two",
		}), http.StatusBadRequest)
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/bookings", bookingRequest{
			AttendeeID: attendeeID, EventID: eventID, NumberOfTickets: -1,
		}), http.StatusBadRequest)
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/bookings", bookingRequest{
			AttendeeID: 99999999, EventID: eventID, NumberOfTickets: 1,
		}), http.StatusNotFound)
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/bookings", bookingRequest{
			AttendeeID: attendeeID, EventID: 99999999, NumberOfTickets: 1,
		}), http.StatusNotFound)

		created := requestJSON(router, http.MethodPost, "/api/bookings", bookingRequest{
			AttendeeID: attendeeID, EventID: eventID, NumberOfTickets: 2,
		})
		assertStatus(t, created, http.StatusCreated)
		bookingID := responseID(t, created)
		assertStatus(t, requestRaw(router, http.MethodGet, fmt.Sprintf("/api/bookings/%d", bookingID), nil), http.StatusOK)
		assertStatus(t, requestRaw(router, http.MethodGet, fmt.Sprintf("/api/attendee-bookings/%d", attendeeID), nil), http.StatusOK)
		assertStatus(t, requestRaw(router, http.MethodGet, "/api/attendee-bookings/99999999", nil), http.StatusNotFound)
		eventBookings := requestRaw(router, http.MethodGet, fmt.Sprintf("/api/events/%d/bookings?page=1&limit=10", eventID), nil)
		assertStatus(t, eventBookings, http.StatusOK)
		assertPaginatedList(t, eventBookings, 10, 1)
		assertStatus(t, requestRaw(router, http.MethodGet, "/api/events/99999999/bookings", nil), http.StatusNotFound)

		ticketTotals := requestRaw(router, http.MethodGet, "/api/events/ticket-totals?page=1&limit=100", nil)
		assertStatus(t, ticketTotals, http.StatusOK)
		var totalsResponse struct {
			Data []struct {
				EventID            int `json:"event_id"`
				TotalTicketsBooked int `json:"total_tickets_booked"`
			} `json:"data"`
		}
		decodeJSON(t, ticketTotals, &totalsResponse)
		if got := findEventTicketTotal(t, totalsResponse.Data, eventID); got != 2 {
			t.Fatalf("expected 2 confirmed tickets for event %d, got %d", eventID, got)
		}
		bookingList := requestRaw(router, http.MethodGet, "/api/bookings?page=1&limit=1", nil)
		assertStatus(t, bookingList, http.StatusOK)
		assertPaginatedList(t, bookingList, 1, 1)

		assertStatus(t, requestJSON(router, http.MethodPost, "/api/bookings", bookingRequest{
			AttendeeID: attendeeID, EventID: eventID, NumberOfTickets: 100,
		}), http.StatusConflict)

		assertStatus(t, requestRaw(router, http.MethodDelete, fmt.Sprintf("/api/events/%d", eventID), nil), http.StatusConflict)
		assertStatus(t, requestRaw(router, http.MethodDelete, fmt.Sprintf("/api/attendees/%d", attendeeID), nil), http.StatusConflict)

		assertStatus(t, requestRaw(router, http.MethodPatch, fmt.Sprintf("/api/bookings/%d/cancel", bookingID), nil), http.StatusOK)
		currentEvent, err := fixture.client.Event.Get(context.Background(), eventID)
		if err != nil {
			t.Fatal(err)
		}
		if currentEvent.AvailableTickets != 12 {
			t.Fatalf("cancelling booking did not restore tickets: available=%d", currentEvent.AvailableTickets)
		}
		ticketTotals = requestRaw(router, http.MethodGet, "/api/events/ticket-totals?page=1&limit=100", nil)
		assertStatus(t, ticketTotals, http.StatusOK)
		decodeJSON(t, ticketTotals, &totalsResponse)
		if got := findEventTicketTotal(t, totalsResponse.Data, eventID); got != 0 {
			t.Fatalf("cancelled booking was counted as booked tickets: got %d", got)
		}
		assertStatus(t, requestRaw(router, http.MethodPatch, fmt.Sprintf("/api/bookings/%d/cancel", bookingID), nil), http.StatusConflict)

		assertStatus(t, requestRaw(router, http.MethodDelete, fmt.Sprintf("/api/events/%d", eventID), nil), http.StatusConflict)
		assertStatus(t, requestRaw(router, http.MethodDelete, fmt.Sprintf("/api/venues/%d", venueID), nil), http.StatusConflict)

		unavailable := requestJSON(router, http.MethodPost, "/api/events", newEventRequest("One ticket left", futureDate, venueID, 1, 1, "upcoming"))
		assertStatus(t, unavailable, http.StatusCreated)
		assertStatus(t, requestJSON(router, http.MethodPost, "/api/bookings", bookingRequest{
			AttendeeID: attendeeID, EventID: responseID(t, unavailable), NumberOfTickets: 2,
		}), http.StatusConflict)

		for _, testCase := range []struct {
			name   string
			date   time.Time
			status string
		}{
			{name: "Cancelled event", date: futureDate, status: "cancelled"},
			{name: "Completed event", date: futureDate, status: "completed"},
			{name: "Past event", date: time.Now().UTC().AddDate(0, 0, -2), status: "upcoming"},
		} {
			eventResponse := requestJSON(router, http.MethodPost, "/api/events", newEventRequest(testCase.name, testCase.date, venueID, 4, 4, testCase.status))
			assertStatus(t, eventResponse, http.StatusCreated)
			assertStatus(t, requestJSON(router, http.MethodPost, "/api/bookings", bookingRequest{
				AttendeeID: attendeeID, EventID: responseID(t, eventResponse), NumberOfTickets: 1,
			}), http.StatusConflict)
		}

		rollbackEvent := requestJSON(router, http.MethodPost, "/api/events", newEventRequest("Rollback event", futureDate, venueID, 3, 3, "upcoming"))
		assertStatus(t, rollbackEvent, http.StatusCreated)
		rollbackEventID := responseID(t, rollbackEvent)
		if _, err := fixture.bookingRepo.Create(context.Background(), &ent.Booking{NumberOfTickets: 1}, int(^uint(0)>>1), rollbackEventID); err == nil {
			t.Fatal("expected invalid attendee foreign key to fail booking transaction")
		}
		afterRollback, err := fixture.client.Event.Get(context.Background(), rollbackEventID)
		if err != nil {
			t.Fatal(err)
		}
		if afterRollback.AvailableTickets != 3 {
			t.Fatalf("failed transaction deducted tickets: available=%d", afterRollback.AvailableTickets)
		}
		count, err := fixture.client.Booking.Query().
			Where(booking.HasEventWith(event.ID(rollbackEventID))).
			Count(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("failed transaction left %d booking records", count)
		}
	})

	t.Run("concurrent bookings cannot overbook", func(t *testing.T) {
		venueID := findIDByName(t, fixture.client, "Updated venue")
		attendeeID := findIDByEmail(t, fixture.client, "avery@example.test")
		eventDate := time.Now().UTC().AddDate(0, 0, 10).Truncate(24 * time.Hour)
		created := requestJSON(router, http.MethodPost, "/api/events", newEventRequest("Concurrency event", eventDate, venueID, 7, 7, "upcoming"))
		assertStatus(t, created, http.StatusCreated)
		eventID := responseID(t, created)

		const requests = 24
		codes := make(chan int, requests)
		var wg sync.WaitGroup
		body, err := json.Marshal(bookingRequest{AttendeeID: attendeeID, EventID: eventID, NumberOfTickets: 1})
		if err != nil {
			t.Fatal(err)
		}
		for range requests {
			wg.Add(1)
			go func() {
				defer wg.Done()
				recorder := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodPost, "/api/bookings", bytes.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				router.ServeHTTP(recorder, req)
				codes <- recorder.Code
			}()
		}
		wg.Wait()
		close(codes)

		successes, conflicts := 0, 0
		for code := range codes {
			switch code {
			case http.StatusCreated:
				successes++
			case http.StatusConflict:
				conflicts++
			default:
				t.Errorf("unexpected concurrent booking response: HTTP %d", code)
			}
		}
		if successes != 7 || conflicts != requests-7 {
			t.Fatalf("expected 7 successful and %d conflicting bookings, got %d and %d", requests-7, successes, conflicts)
		}

		updatedEvent, err := fixture.client.Event.Get(context.Background(), eventID)
		if err != nil {
			t.Fatal(err)
		}
		bookings, err := fixture.client.Booking.Query().
			Where(
				booking.HasEventWith(event.ID(eventID)),
				booking.StatusEQ(booking.StatusConfirmed),
			).
			All(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		confirmedTickets := 0
		for _, confirmedBooking := range bookings {
			confirmedTickets += confirmedBooking.NumberOfTickets
		}
		if updatedEvent.AvailableTickets < 0 {
			t.Fatalf("available tickets became negative: %d", updatedEvent.AvailableTickets)
		}
		if confirmedTickets > updatedEvent.TotalCapacity {
			t.Fatalf("confirmed tickets %d exceed capacity %d", confirmedTickets, updatedEvent.TotalCapacity)
		}
		if updatedEvent.AvailableTickets+confirmedTickets != updatedEvent.TotalCapacity {
			t.Fatalf("ticket inventory is inconsistent: available=%d confirmed=%d total=%d",
				updatedEvent.AvailableTickets, confirmedTickets, updatedEvent.TotalCapacity)
		}

		topBookers := requestRaw(router, http.MethodGet, "/api/attendees/most-tickets?page=1&limit=10", nil)
		assertStatus(t, topBookers, http.StatusOK)
		var topBookersResponse struct {
			Data []struct {
				AttendeeID         int    `json:"attendee_id"`
				TotalTicketsBooked int    `json:"total_tickets_booked"`
				Name               string `json:"name"`
			} `json:"data"`
		}
		decodeJSON(t, topBookers, &topBookersResponse)
		if len(topBookersResponse.Data) != 1 ||
			topBookersResponse.Data[0].AttendeeID != attendeeID ||
			topBookersResponse.Data[0].TotalTicketsBooked != 7 {
			t.Fatalf("unexpected maximum ticket bookers: %+v", topBookersResponse.Data)
		}
	})
}

func TestHandlersRejectMalformedAndMistypedJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	routes.RegisterVenueRoutes(router, handlers.NewVenueHandler(nil))
	routes.RegisterEventRoutes(router, handlers.NewEventHandler(nil))
	routes.RegisterAttendeeRoutes(router, handlers.NewAttendeeHandler(nil))
	routes.RegisterBookingRoutes(router, handlers.NewBookingHandler(nil))

	for _, testCase := range []struct {
		name string
		path string
		body string
	}{
		{name: "venue malformed", path: "/api/venues", body: `{"name":`},
		{name: "venue wrong type", path: "/api/venues", body: `{"name":"Room","max_capacity":"large"}`},
		{name: "event malformed", path: "/api/events", body: `{"event_date":`},
		{name: "event wrong type", path: "/api/events", body: `{"total_capacity":"large"}`},
		{name: "attendee malformed", path: "/api/attendees", body: `{"email":`},
		{name: "attendee wrong type", path: "/api/attendees", body: `{"email":12}`},
		{name: "booking malformed", path: "/api/bookings", body: `{"event_id":`},
		{name: "booking wrong type", path: "/api/bookings", body: `{"number_of_tickets":"one"}`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			response := requestRaw(router, http.MethodPost, testCase.path, []byte(testCase.body))
			assertStatus(t, response, http.StatusBadRequest)
		})
	}
}

func newAPITestFixture(t *testing.T) *apiTestFixture {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("EVENT_MANAGEMENT_TEST_DATABASE_URL"))
	if dsn == "" {
		t.Skip("set EVENT_MANAGEMENT_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}

	parsedDSN, err := url.Parse(dsn)
	if err != nil || (parsedDSN.Scheme != "postgres" && parsedDSN.Scheme != "postgresql") {
		t.Fatal("EVENT_MANAGEMENT_TEST_DATABASE_URL must be a PostgreSQL URL")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	adminDB, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("open test PostgreSQL: %v", err)
	}
	if err := adminDB.PingContext(ctx); err != nil {
		adminDB.Close()
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	if _, err := adminDB.ExecContext(ctx, `CREATE EXTENSION IF NOT EXISTS pg_trgm`); err != nil {
		adminDB.Close()
		t.Fatalf("enable pg_trgm in test database: %v", err)
	}

	schemaName := fmt.Sprintf("event_management_test_%d", time.Now().UnixNano())
	if _, err := adminDB.ExecContext(ctx, "CREATE SCHEMA "+schemaName); err != nil {
		adminDB.Close()
		t.Fatalf("create isolated test schema: %v", err)
	}

	t.Cleanup(func() {
		_, _ = adminDB.ExecContext(context.Background(), "DROP SCHEMA "+schemaName+" CASCADE")
		_ = adminDB.Close()
	})

	query := parsedDSN.Query()
	query.Set("options", "-c search_path="+schemaName+",public")
	parsedDSN.RawQuery = query.Encode()
	client, err := ent.Open("postgres", parsedDSN.String())
	if err != nil {
		t.Fatalf("open Ent test client: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })

	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("migrate isolated test schema: %v", err)
	}

	gin.SetMode(gin.TestMode)
	venueRepo := repositories.NewVenueRepository(client)
	eventRepo := repositories.NewEventRepository(client)
	attendeeRepo := repositories.NewAttendeeRepository(client)
	bookingRepo := repositories.NewBookingRepository(client)

	router := gin.New()
	routes.RegisterVenueRoutes(router, handlers.NewVenueHandler(services.NewVenueService(venueRepo)))
	routes.RegisterEventRoutes(router, handlers.NewEventHandler(services.NewEventService(eventRepo, venueRepo)))
	routes.RegisterAttendeeRoutes(router, handlers.NewAttendeeHandler(services.NewAttendeeService(attendeeRepo)))
	routes.RegisterBookingRoutes(router, handlers.NewBookingHandler(services.NewBookingService(bookingRepo, attendeeRepo, eventRepo)))

	return &apiTestFixture{router: router, client: client, bookingRepo: bookingRepo}
}

func newEventRequest(name string, eventDate time.Time, venueID, capacity, available int, status string) eventRequest {
	return eventRequest{
		Name:             name,
		Description:      "Integration test event",
		EventDate:        eventDate,
		StartTime:        "10:00",
		EndTime:          "12:00",
		TotalCapacity:    capacity,
		AvailableTickets: available,
		Status:           status,
		VenueID:          venueID,
	}
}

func requestJSON(router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	data, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	return requestRaw(router, method, path, data)
}

func requestRaw(router http.Handler, method, path string, body []byte) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	router.ServeHTTP(recorder, request)
	return recorder
}

func assertStatus(t *testing.T, response *httptest.ResponseRecorder, expected int) {
	t.Helper()
	if response.Code != expected {
		t.Fatalf("expected HTTP %d, got %d: %s", expected, response.Code, response.Body.String())
	}
}

func responseID(t *testing.T, response *httptest.ResponseRecorder) int {
	t.Helper()
	var entity struct {
		ID int `json:"id"`
	}
	decodeJSON(t, response, &entity)
	if entity.ID <= 0 {
		t.Fatalf("response did not contain a valid ID: %s", response.Body.String())
	}
	return entity.ID
}

func decodeJSON(t *testing.T, response *httptest.ResponseRecorder, target any) {
	t.Helper()
	if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
		t.Fatalf("decode response JSON: %v; body: %s", err, response.Body.String())
	}
}

func assertPaginatedList(t *testing.T, response *httptest.ResponseRecorder, limit, total int) {
	t.Helper()
	var result struct {
		Data       []json.RawMessage `json:"data"`
		Pagination struct {
			Page  int `json:"page"`
			Limit int `json:"limit"`
			Total int `json:"total"`
		} `json:"pagination"`
	}
	decodeJSON(t, response, &result)
	if len(result.Data) == 0 || result.Pagination.Page != 1 || result.Pagination.Limit != limit || result.Pagination.Total != total {
		t.Fatalf("unexpected paginated response: %s", response.Body.String())
	}
}

func assertEventListTotal(t *testing.T, response *httptest.ResponseRecorder, total int) {
	t.Helper()
	assertStatus(t, response, http.StatusOK)
	var result struct {
		Pagination struct {
			Total int `json:"total"`
		} `json:"pagination"`
	}
	decodeJSON(t, response, &result)
	if result.Pagination.Total != total {
		t.Fatalf("expected event list total %d, got %d: %s", total, result.Pagination.Total, response.Body.String())
	}
}

func findEventTicketTotal(t *testing.T, totals []struct {
	EventID            int `json:"event_id"`
	TotalTicketsBooked int `json:"total_tickets_booked"`
}, eventID int) int {
	t.Helper()
	for _, total := range totals {
		if total.EventID == eventID {
			return total.TotalTicketsBooked
		}
	}
	t.Fatalf("event %d missing from ticket totals", eventID)
	return -1
}

func findIDByName(t *testing.T, client *ent.Client, name string) int {
	t.Helper()
	entity, err := client.Venue.Query().Where(venue.NameEQ(name)).Only(context.Background())
	if err != nil {
		t.Fatalf("find venue %q: %v", name, err)
	}
	return entity.ID
}

func findIDByEmail(t *testing.T, client *ent.Client, email string) int {
	t.Helper()
	entity, err := client.Attendee.Query().Where(attendee.EmailEQ(email)).Only(context.Background())
	if err != nil {
		t.Fatalf("find attendee %q: %v", email, err)
	}
	return entity.ID
}
