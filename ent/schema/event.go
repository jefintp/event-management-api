package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"time"
)

type Event struct {
	ent.Schema
}

func (Event) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("description"),
		field.Time("event_date"),
		field.String("start_time"),
		field.String("end_time"),
		field.Int("total_capacity").Positive(),
		field.Int("available_tickets").NonNegative(),
		field.Enum("status").
			Values("upcoming", "ongoing", "completed", "cancelled").
			Default("upcoming"),
		field.Time("created_at").
			Default(time.Now).
			Annotations(entsql.DefaultExpr("CURRENT_TIMESTAMP")),
	}
}

func (Event) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"events_total_capacity_positive":       "total_capacity > 0",
			"events_available_tickets_nonnegative": "available_tickets >= 0",
			"events_available_tickets_capacity":    "available_tickets <= total_capacity",
		}),
	}
}

func (Event) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("name").
			Annotations(entsql.IndexType("GIN"), entsql.OpClass("gin_trgm_ops")),
		index.Fields("event_date"),
		index.Fields("status", "event_date"),
		index.Edges("venue"),
	}
}

func (Event) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("venue", Venue.Type).
			Ref("events").
			Unique().
			Required(),
		edge.To("bookings", Booking.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}
