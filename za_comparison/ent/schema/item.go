package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Item holds the schema definition for the Item entity used in ORM benchmarks.
type Item struct {
	ent.Schema
}

// Fields of the Item.
func (Item) Fields() []ent.Field {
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
		field.Int64("qty"),
		field.String("notes").
			Default(""),
	}
}

// Edges of the Item.
func (Item) Edges() []ent.Edge {
	return nil
}
