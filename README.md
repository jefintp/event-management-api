# Event Management and Ticket Booking API

A REST API for managing venues, events, attendees, and event ticket bookings. It is implemented in Go with Gin, PostgreSQL, and Ent. The API separates HTTP handling, business rules, and database access into handler, service, and repository layers.

## Features

- Create, list, retrieve, update, and delete venues, events, and attendees.
- Search event names using case-insensitive partial matching.
- Filter events by calendar date and status; filters can be combined with search.
- Paginate event, venue, attendee, and booking lists.
- Create and retrieve bookings, including an attendee's bookings.
- Cancel a confirmed booking and restore its tickets.
- Validate event capacity against venue capacity and protect records with existing relationships from deletion.
- Perform ticket deduction and booking creation in a database transaction to prevent overbooking.
- Apply Ent schema migrations automatically when the server starts.

## Technology

- Go (the module declares Go `1.27.2`)
- Gin `1.12.0`
- PostgreSQL with the `pg_trgm` extension
- Ent ORM `0.14.6`
- `lib/pq` PostgreSQL driver

## Project layout

```text
.
├── main.go                    # Application entry point and route wiring
├── go.mod
├── go.sum
├── .env                       # Local database configuration
├── api_integration_test.go    # API and PostgreSQL integration tests
├── database/
│   ├── database.go            # PostgreSQL connection and pg_trgm setup
│   └── migrate.go             # Ent schema migration
├── ent/
│   ├── generate.go            # Ent code-generation directive
│   ├── schema/                # Authoritative Ent schema definitions
│   └── ...                    # Generated Ent client and migration code
├── docs/
│   └── er-diagram.md          # Entity-relationship diagram
├── handlers/                  # HTTP binding, response, and pagination handling
├── pagination/                # Shared pagination types and metadata
├── repositories/              # Ent queries and database transactions
├── routes/                    # Gin route registration
└── services/                  # Validation and business rules
```

Generated files under `ent/` should be regenerated from `ent/schema/`; do not edit them directly.

## Data model

The ER diagram below reflects the Ent schemas and PostgreSQL relationships. See [docs/er-diagram.md](docs/er-diagram.md) for the full attribute and constraint notes.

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

## Prerequisites

- Go `1.27.2` or a compatible later Go release.
- PostgreSQL, with a database and role available to the application.
- The PostgreSQL `pg_trgm` extension. The application runs `CREATE EXTENSION IF NOT EXISTS pg_trgm` during connection setup; the extension must be installed on the PostgreSQL server and the database user must have permission to create it if it is not already enabled.

## PostgreSQL setup

Connect as a PostgreSQL administrator and create an application role and database. Replace the sample password with a secure value:

```sql
CREATE ROLE event_app LOGIN PASSWORD 'replace-with-a-secure-password';
CREATE DATABASE event_management OWNER event_app;
```

The application enables `pg_trgm` on startup for the event-name search index. To enable it manually instead:

```sh
psql -U event_app -d event_management -c "CREATE EXTENSION IF NOT EXISTS pg_trgm;"
```

## Configure the environment

The application loads a `.env` file from the working directory using `godotenv`. It also reads the same settings from the process environment.

Create `.env` in the project root:

```dotenv
DB_HOST=localhost
DB_PORT=5432
DB_USER=event_app
DB_PASSWORD=replace-with-a-secure-password
DB_NAME=event_management
DB_SSLMODE=disable
```

`DB_SSLMODE` is passed to the PostgreSQL driver. Use a mode appropriate for your environment; `disable` is commonly used for local development.

## Install dependencies and run

From the project root:

```sh
go mod download
go run .
```

At startup the application connects to PostgreSQL, enables `pg_trgm` if needed, runs Ent's `client.Schema.Create` migration, and starts Gin on port `8080`.

```text
http://localhost:8080
```

There is no separate migration CLI or hand-written migration directory in this project. The schema definitions in `ent/schema/` are applied by the application during startup.

To regenerate Ent code after changing a schema:

```sh
go generate ./ent
```

Run the test suite with:

```sh
go test ./...
```

The PostgreSQL integration test uses a dedicated, disposable database URL in `EVENT_MANAGEMENT_TEST_DATABASE_URL`. When configured, it enables `pg_trgm` in that database, then creates and drops a uniquely named test schema; the extension remains installed. Without this variable, the PostgreSQL integration test is skipped; the handler JSON-binding tests still run.

## API

Base URL: `http://localhost:8080`

All request bodies are JSON. Create endpoints return `201 Created`; successful reads, updates, deletes, and cancellation return `200 OK`.

### Health

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/health` | Check that the API process is running. |

Example response:

```json
{
  "success": true,
  "message": "Event Management API is running"
}
```

### Venues

| Method | Path | Purpose |
|---|---|---|
| `POST` | `/api/venues` | Create a venue. |
| `GET` | `/api/venues` | List venues. Supports pagination. |
| `GET` | `/api/venues/:id` | Retrieve a venue. |
| `PUT` | `/api/venues/:id` | Update a venue. Send the full venue fields. |
| `DELETE` | `/api/venues/:id` | Delete a venue if it has no associated events. |

Create/update body:

```json
{
  "name": "City Hall",
  "address": "123 Main Street",
  "max_capacity": 500
}
```

`max_capacity` must be positive. A venue cannot be deleted while events are associated with it, and its capacity cannot be reduced below an associated event's capacity.

### Events

| Method | Path | Purpose |
|---|---|---|
| `POST` | `/api/events` | Create an event. |
| `GET` | `/api/events` | List events; supports search, filters, and pagination. |
| `GET` | `/api/events/available` | List events with at least one available ticket. |
| `GET` | `/api/events/full-capacity` | List events with no available tickets. |
| `GET` | `/api/events/ticket-totals` | List each event's confirmed tickets booked. |
| `GET` | `/api/events/:id` | Retrieve an event. |
| `GET` | `/api/events/:id/bookings` | List bookings for an event. |
| `PUT` | `/api/events/:id` | Update an event. Send the full event fields. |
| `DELETE` | `/api/events/:id` | Delete an event if it has no associated bookings. |

Create/update body:

```json
{
  "name": "Technology Summit",
  "description": "A conference about technology",
  "event_date": "2026-12-20T00:00:00Z",
  "start_time": "09:00",
  "end_time": "17:00",
  "total_capacity": 300,
  "available_tickets": 300,
  "status": "upcoming",
  "venue_id": 1
}
```

`event_date` must be a JSON timestamp accepted by Go's `time.Time` parser (for example, RFC 3339). `start_time` and `end_time` use `HH:MM`; the end time must be later than the start time. Event status must be one of `upcoming`, `ongoing`, `completed`, or `cancelled`. Total capacity must be positive, available tickets must be between zero and total capacity, and total capacity cannot exceed the venue's maximum capacity.

#### Search and filters

`GET /api/events` accepts:

| Parameter | Meaning |
|---|---|
| `search` | Case-insensitive partial match against the event name. |
| `date` | Match an event's calendar date, formatted as `YYYY-MM-DD`. |
| `status` | Match one allowed event status: `upcoming`, `ongoing`, `completed`, or `cancelled`. |

Parameters can be combined. If none are supplied, all events are listed (subject to pagination).

Example:

```text
GET /api/events?search=tech&date=2026-12-20&status=upcoming
```

`GET /api/events?status=upcoming` lists events whose status is `upcoming`. The `/available` and `/full-capacity` endpoints filter by inventory (`available_tickets > 0` and `available_tickets = 0`, respectively). Ticket totals count only confirmed bookings; cancelled bookings are excluded. The `/ticket-totals` and `/:id/bookings` endpoints support pagination.

### Attendees

| Method | Path | Purpose |
|---|---|---|
| `POST` | `/api/attendees` | Register an attendee. |
| `GET` | `/api/attendees` | List attendees. Supports pagination. |
| `GET` | `/api/attendees/most-tickets` | List the attendee(s) with the highest number of confirmed tickets booked. |
| `GET` | `/api/attendees/:id` | Retrieve an attendee. |
| `PUT` | `/api/attendees/:id` | Update an attendee. Send the full attendee fields. |
| `DELETE` | `/api/attendees/:id` | Delete an attendee if they have no associated bookings. |

Create/update body:

```json
{
  "name": "Jordan Lee",
  "email": "jordan@example.com",
  "phone_number": "+1-555-0100"
}
```

Name, email, and phone number are required. Email addresses must be valid and unique.

`/most-tickets` returns all attendees tied for the highest total of confirmed tickets; cancelled bookings are not counted. The result supports pagination.

## Required queries

The following query operations are available through the REST API:

| Requirement | Request | Behavior |
|---|---|---|
| List upcoming events | `GET /api/events?status=upcoming` | Filters on event status. It does not additionally exclude events with past dates. |
| Find events with available tickets | `GET /api/events/available?page=1&limit=10` | Returns events where `available_tickets > 0`. |
| Find bookings for an event | `GET /api/events/{id}/bookings?page=1&limit=10` | Returns the event's bookings, with attendee and event details. |
| Find bookings for an attendee | `GET /api/attendee-bookings/{attendee_id}` | Returns the attendee's bookings, with event details. |
| Calculate tickets booked per event | `GET /api/events/ticket-totals?page=1&limit=10` | Returns a confirmed-ticket total for each event; cancelled bookings are excluded. |
| Find events at full capacity | `GET /api/events/full-capacity?page=1&limit=10` | Returns events where `available_tickets = 0`. |
| Find attendees with the maximum tickets booked | `GET /api/attendees/most-tickets?page=1&limit=10` | Returns all attendees tied for the highest total of confirmed tickets; cancelled bookings are excluded. |

Endpoints marked with pagination accept positive `page` and `limit` values (defaults: `1` and `10`).

### Bookings

| Method | Path | Purpose |
|---|---|---|
| `POST` | `/api/bookings` | Create a booking. |
| `GET` | `/api/bookings` | List bookings. Supports pagination. |
| `GET` | `/api/bookings/:id` | Retrieve a booking. |
| `PATCH` | `/api/bookings/:id/cancel` | Cancel a confirmed booking and restore its tickets. |
| `GET` | `/api/attendee-bookings/:attendee_id` | List bookings for an attendee. |
| `GET` | `/api/events/:id/bookings` | List bookings for an event. Supports pagination. |

Create body:

```json
{
  "attendee_id": 1,
  "event_id": 1,
  "number_of_tickets": 2
}
```

The attendee and event must exist, and ticket quantity must be positive. Bookings are rejected for cancelled or completed events, events in the past, or requests exceeding the available ticket count. A successful booking starts with status `confirmed`.

Booking creation runs the conditional ticket deduction and booking insert in one database transaction. The conditional update checks event status, date, and available inventory, preventing concurrent requests from overbooking. If the booking insert fails, the ticket deduction is rolled back.

Cancellation changes a confirmed booking to `cancelled` and restores its ticket quantity in a transaction. Repeating a cancellation returns a conflict; tickets are not restored twice.

Example booking response:

```json
{
  "id": 10,
  "number_of_tickets": 2,
  "booking_date": "2026-12-11T12:00:00Z",
  "status": "confirmed",
  "edges": {}
}
```

Successful cancellation response:

```json
{
  "message": "Booking cancelled successfully"
}
```

### Pagination

The list endpoints below accept `page` and `limit`:

- `GET /api/venues`
- `GET /api/events`
- `GET /api/attendees`
- `GET /api/bookings`
- `GET /api/events/available`
- `GET /api/events/full-capacity`
- `GET /api/events/ticket-totals`
- `GET /api/events/:id/bookings`
- `GET /api/attendees/most-tickets`

Both values must be positive integers. Defaults are `page=1` and `limit=10`. Invalid values return `400 Bad Request`. The attendee-bookings endpoint is not paginated.

Paginated responses use this shape:

```json
{
  "data": [],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 0,
    "total_pages": 0
  }
}
```

Example event-list response:

```json
{
  "data": [
    {
      "id": 1,
      "name": "Technology Summit",
      "description": "A conference about technology",
      "event_date": "2026-12-20T00:00:00Z",
      "start_time": "09:00",
      "end_time": "17:00",
      "total_capacity": 300,
      "available_tickets": 300,
      "status": "upcoming",
      "created_at": "2026-12-01T10:00:00Z",
      "edges": {
        "venue": {
          "id": 1,
          "name": "City Hall",
          "address": "123 Main Street",
          "max_capacity": 500,
          "edges": {}
        }
      }
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 1,
    "total_pages": 1
  }
}
```

When nothing matches, `data` is an empty array.

## HTTP status codes and errors

Errors are returned as JSON with an `error` field:

```json
{
  "error": "number of tickets must be greater than zero"
}
```

| Status | Meaning |
|---|---|
| `200 OK` | Successful read, update, delete, or cancellation. |
| `201 Created` | Resource created successfully. |
| `400 Bad Request` | Malformed JSON, incorrect JSON field types, invalid values, IDs, filters, or pagination. |
| `404 Not Found` | Requested venue, event, attendee, booking, or referenced resource does not exist. |
| `409 Conflict` | Duplicate attendee email, unavailable tickets, repeated cancellation, or a relationship/capacity conflict. |
| `500 Internal Server Error` | Unexpected server or database error. Internal details are logged; raw database errors are not returned to the client. |

Validation and business-rule errors use meaningful public messages. Unexpected errors return a generic internal-server-error message.
