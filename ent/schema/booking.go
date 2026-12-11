package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Booking struct {
	ent.Schema
}

func (Booking) Fields() []ent.Field {
	return []ent.Field{
		field.Int("number_of_tickets").Positive(),
		field.Time("booking_date").
			Default(time.Now).
			Annotations(entsql.DefaultExpr("CURRENT_TIMESTAMP")),
		field.Enum("status").
			Values("confirmed", "cancelled").
			Default("confirmed"),
	}
}

func (Booking) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"bookings_number_of_tickets_positive": "number_of_tickets > 0",
		}),
	}
}

func (Booking) Indexes() []ent.Index {
	return []ent.Index{
		index.Edges("attendee"),
		index.Edges("event"),
	}
}

func (Booking) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("attendee", Attendee.Type).
			Ref("bookings").
			Unique().
			Required(),
		edge.From("event", Event.Type).
			Ref("bookings").
			Unique().
			Required(),
	}
}
