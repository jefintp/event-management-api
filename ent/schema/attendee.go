package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Attendee struct {
	ent.Schema
}

func (Attendee) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("email").
			NotEmpty().
			Unique(),
		field.String("phone_number").NotEmpty(),
		field.Time("registered_at").
			Default(time.Now).
			Annotations(entsql.DefaultExpr("CURRENT_TIMESTAMP")),
	}
}

func (Attendee) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("bookings", Booking.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}
