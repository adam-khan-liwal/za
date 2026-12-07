package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Child holds the schema definition for the Child entity used in relation benchmarks.
type Child struct {
	ent.Schema
}

// Fields of the Child.
func (Child) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").
			Unique().
			Immutable(),
		field.String("sis_nith").
			Default(""),
		field.String("smwn_nith").
			Default(""),
		field.String("name"),
		field.Int64("qty"),
		field.String("notes").
			Default(""),
	}
}

// Edges of the Child.
func (Child) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("parent", Parent.Type).
			Ref("children").
			Unique(),
	}
}
