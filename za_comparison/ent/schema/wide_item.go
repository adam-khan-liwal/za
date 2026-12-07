package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// WideItem holds the 50-field schema definition for wide-model ORM benchmarks.
type WideItem struct {
	ent.Schema
}

// Fields of the WideItem (50 fields total).
func (WideItem) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").Unique().Immutable(),
		field.String("sis_nith").Default(""),
		field.String("smwn_nith").Default(""),
		field.String("name"),
		field.String("category"),
		field.Int64("qty"),
		field.String("notes").Default(""),
		field.String("f01").Default(""),
		field.String("f02").Default(""),
		field.String("f03").Default(""),
		field.String("f04").Default(""),
		field.String("f05").Default(""),
		field.String("f06").Default(""),
		field.String("f07").Default(""),
		field.String("f08").Default(""),
		field.String("f09").Default(""),
		field.String("f10").Default(""),
		field.String("f11").Default(""),
		field.String("f12").Default(""),
		field.String("f13").Default(""),
		field.String("f14").Default(""),
		field.String("f15").Default(""),
		field.String("f16").Default(""),
		field.String("f17").Default(""),
		field.String("f18").Default(""),
		field.String("f19").Default(""),
		field.String("f20").Default(""),
		field.String("f21").Default(""),
		field.String("f22").Default(""),
		field.Int64("f23").Default(0),
		field.Int64("f24").Default(0),
		field.Int64("f25").Default(0),
		field.Int64("f26").Default(0),
		field.Int64("f27").Default(0),
		field.Int64("f28").Default(0),
		field.Int64("f29").Default(0),
		field.Int64("f30").Default(0),
		field.Int64("f31").Default(0),
		field.Int64("f32").Default(0),
		field.Int64("f33").Default(0),
		field.Int64("f34").Default(0),
		field.Int64("f35").Default(0),
		field.Int64("f36").Default(0),
		field.Int64("f37").Default(0),
		field.Int64("f38").Default(0),
		field.Int64("f39").Default(0),
		field.Int64("f40").Default(0),
		field.Int64("f41").Default(0),
		field.Int64("f42").Default(0),
		field.Int64("f43").Default(0),
	}
}

// Edges of the WideItem.
func (WideItem) Edges() []ent.Edge {
	return nil
}
