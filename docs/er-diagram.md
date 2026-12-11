# Event Management and Ticket Booking ER Diagram

The diagram reflects the Ent schemas and generated PostgreSQL table/column names. In particular, the generated foreign-key columns are `venue_events`, `attendee_bookings`, and `event_bookings`.

```mermaid
erDiagram
    VENUES ||--o{ EVENTS : hosts
    EVENTS ||--o{ BOOKINGS : receives
    ATTENDEES ||--o{ BOOKINGS : makes

    VENUES {
        int id PK
        string name
        string address
        int max_capacity
    }

    EVENTS {
        int id PK
        string name
        string description
        timestamp event_date
        string start_time
        string end_time
        int total_capacity
        int available_tickets
        enum status
        timestamp created_at
        int venue_events FK
    }

    ATTENDEES {
        int id PK
        string name
        string email UK
        string phone_number
        timestamp registered_at
    }

    BOOKINGS {
        int id PK
        int number_of_tickets
        timestamp booking_date
        enum status
        int attendee_bookings FK
        int event_bookings FK
    }
```

## Relationships and constraints

- **Venue to Event:** one venue can host zero or more events. Each event has exactly one required venue, stored in `events.venue_events`, referencing `venues.id`.
- **Event to Booking:** one event can have zero or more bookings. Each booking belongs to exactly one required event, stored in `bookings.event_bookings`, referencing `events.id`.
- **Attendee to Booking:** one attendee can have zero or more bookings. Each booking belongs to exactly one required attendee, stored in `bookings.attendee_bookings`, referencing `attendees.id`.
- Every entity's `id` is its primary key. The foreign-key columns are required (not nullable), and the relationship foreign keys use `RESTRICT` on delete.
- `attendees.email` has a unique constraint.
- Event `status` values are `upcoming`, `ongoing`, `completed`, and `cancelled`; booking `status` values are `confirmed` and `cancelled`.
- Schema checks enforce positive venue maximum capacity, positive event total capacity, available tickets between zero and total capacity, and positive booking ticket quantity.
- Event status defaults to `upcoming`, booking status defaults to `confirmed`, and `created_at`, `registered_at`, and `booking_date` default to the current timestamp.
