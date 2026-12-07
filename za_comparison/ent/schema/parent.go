package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Parent holds the schema definition for the Parent entity used in relation benchmarks.
type Parent struct {
	ent.Schema
}

// Fields of the Parent.
func (Parent) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").
			Unique().
			Immutable(),
		field.String("sis_nith").
			Default(""),
		field.String("smwn_nith").
			Default(""),
		field.String("name"),
		field.String("category"),
	}
}

// Edges of the Parent.
func (Parent) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("children", Child.Type),
	}
}
