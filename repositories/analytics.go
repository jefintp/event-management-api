package repositories

type EventTicketTotal struct {
	EventID            int    `json:"event_id"`
	EventName          string `json:"event_name"`
	TotalTicketsBooked int    `json:"total_tickets_booked"`
}

type AttendeeTicketTotal struct {
	AttendeeID         int    `json:"attendee_id"`
	Name               string `json:"name"`
	TotalTicketsBooked int    `json:"total_tickets_booked"`
}
