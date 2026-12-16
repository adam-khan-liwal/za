# `za` — Type-Safe Go ORM Without Struct Tags

> In Pashto, *za* (ځه) means "go".

`za` models each database column as its own strongly-typed Go struct instead of untyped struct tags. Queries, partial updates, and schema definitions are compile-time checked using field pointers (`&tmplt.Category`, `&item.Qty`).

---

## Quick Example

### 1. Define Fields & Model

```go
package main

import (
	"log"
	"za"
)

// Reusable, strongly-typed column structs
type Name struct{ za.TextFieldVarchar100 }
type Category struct{ za.TextFieldVarchar100 }
type Qty struct{ za.IntegerField }

type Product struct {
	za.DBItem
	za.Model[*Product]

	Name     Name
	Category Category
	Qty      Qty
}

func (*Product) CustomTableName() string             { return "products" }
func (*Product) TableJoin() []za.TableJoinI          { return nil }
func (p *Product) GetName(za.DBItemI, string) string { return p.Name.Value }
func (*Product) NewInstance() *Product               { return &Product{} }
func (p *Product) SelectFields() []za.Field {
	return []za.Field{&p.ID, &p.CreatedAt, &p.UpdatedAt, &p.Name, &p.Category, &p.Qty}
}
```

> Tip: [`cmd/za-gen`](./cmd/za-gen/field_table_gen.go) can generate `FieldName()`, `CustomTableName()`, and `SelectFields()` for you.

### 2. Connect & Auto-Migrate

```go
conn := za.NewDBConnection(&za.DBConnection{
	DBName:   "app_db",
	IsSQLite: true, // enables WAL mode & safe write pooling
})
if err := conn.ConnectSQLitePath("."); err != nil {
	log.Fatal(err)
}
defer conn.Close()

// Creates table if missing, or runs ALTER TABLE ADD COLUMN for new fields
if err := conn.CreateOrUpdateTable(za.TableName(&Product{}), &Product{}); err != nil {
	log.Fatal(err)
}
```

### 3. Insert, Query, Update, Delete

```go
// Insert
p := Product{}
p.Name.Value = "Mechanical Keyboard"
p.Category.Value = "electronics"
p.Qty.Value = 10
if err := za.InsertFull(conn, &p); err != nil {
	log.Fatal(err)
}

// Query (compile-time checked field pointers, no column strings)
tmplt := &Product{}
q := za.NewQuery(conn, tmplt)
q.S.WhereEq(&tmplt.Category, "electronics")
q.S.Where(&tmplt.Qty, za.OpGt, 0)
q.S.OrderBy(&tmplt.Qty, za.OrderDesc)
q.S.Limit = 20

items, err := za.Get(q)
first, err := za.First(q)
byID, err := za.GetByID(za.NewQuery(conn, &Product{}), p.GetID())

// Partial update (updates only Qty)
p.Qty.Value = 25
err = za.Update(&p, &p.Qty)

// Delete
err = za.Delete(&p)
```

---

## More Examples

### Custom Field Types & Methods

Attach SQL types, defaults, and domain methods directly to a field struct and reuse it across models:

```go
type Price struct{ za.MoneyAmountField }

func (*Price) ColumnType(*za.DBConnection) za.DBColumnType {
	return za.DBColumnType{Type: "DECIMAL(12,2)", DefaultValue: "0"}
}
func (f *Price) IsPositive() bool { return f.Value.IsPositive() }
```

### Foreign Keys & Eager Loading

```go
type CustomerID struct{ za.ForeignKeyItemField[*Customer] }

// Lazy load
customer, err := order.Customer.GetRelatedItem(conn)

// Batched eager loading (avoids N+1)
q := za.NewQuery(conn, &Order{})
q = za.Preload(q, func(o *Order) za.RelationField { return &o.Customer })
q = za.PreloadChildren(q, &OrderItem{},
	func(c *OrderItem) za.PrimaryFieldI { return &c.OrderID },
	func(o *Order, c *OrderItem) { o.Items = append(o.Items, c) },
)
orders, err := za.Get(q)
```

### Batch Insert, Streaming & Transactions

```go
// Batch insert
err := za.InsertNewMany(conn, []*Product{&p1, &p2}, func(item *Product) []za.Field {
	return []za.Field{&item.Name, &item.Category, &item.Qty}
}, "", nil)

// Keyset pagination
err = za.ForEachKeyset(za.NewQuery(conn, &Product{}), 500, func(batch []*Product) error {
	for _, item := range batch {
		_ = item.Name.Value
	}
	return nil
})

// Transactions
err = conn.WithTx(ctx, func(tx *sql.Tx) error {
	q := za.WithContext(za.NewQuery(conn, &Product{}), ctx)
	q.S.SetTx(tx)
	_, err := za.First(q)
	if errors.Is(err, za.ErrNotFound) {
		return nil
	}
	return err
})
```

---

## Features

- **Zero-string queries & partial updates:** Rename a field or change its type and the Go compiler catches every broken query.
- **SQLite & MySQL/MariaDB:** Supports `modernc.org/sqlite` (WAL mode + serialized write pooling) and `go-sql-driver/mysql`.
- **Selectable primary keys (build tags):** `ulidstr` (27-char ULID string), `ulid` (16-byte binary ULID), or `int` (auto-increment `int64`).
- **Built-in field primitives:** `TextField`, `TextFieldVarchar10/25/100`, `IntegerField`, `TinyIntField`, `MoneyAmountField`, `DecimalField`, `DatetimeField`, `TimeField`, `TimestampField`, `PointField`, `CacheField`.
- **Auto-migration:** `CreateOrUpdateTable` creates missing tables, adds new columns, creates indexes, and supports SQLite FTS5.

---

## Code Generation & Testing

Generate default `FieldName()`, `CustomTableName()`, and `SelectFields()` methods (existing custom methods are preserved):

```bash
go run za/cmd/za-gen -dir . -tags ulidstr -out za_fields_tables_gen.go
```

Run tests with a primary key build tag (`ulidstr` is standard):

```bash
go test -tags=ulidstr ./...
```

---

## Benchmarks

Benchmarked on SQLite (`modernc.org/sqlite`, WAL mode) in [`za_comparison`](./za_comparison) *(benchmark code was written by AI)*:

![Go ORM Benchmark Comparison](./za_comparison/benchmark_comparison.jpg)

- **Wide-model partial updates (50 fields):** `za.Update` runs in **32.5 µs** (`1.03x` `raw_sql`), vs. `45.5 µs` (GORM), `86.4 µs` (Laravel Go), and `193.1 µs` (Ent).
- **Lower allocations (1,000-row scan):** `485.5 KB` vs. `620.6 KB` (Ent), `659.0 KB` (Laravel Go), `724.9 KB` (GORM).
- **Preloading (100 parents x 10 children):** `za.Preload` (**3.22 ms**) and `za.PreloadChildren` (**3.30 ms**) match Ent/Laravel Go with lower memory (`650.5 KB` / `595.2 KB`) and beat GORM (`4.84 ms` / `4.75 ms`).
- **Small binary size (100 table structs):** **10.82 MB** (`7.10 MB` stripped), vs. **17.76 MB** (GORM), **29.34 MB** (Laravel Go), and **44.55 MB** (Ent).
