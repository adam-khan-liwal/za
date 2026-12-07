# `za` — The Go ORM Where **Fields Are First-Class Typed Structs (No Struct Tags)**

> **In Pashto, *za* (ځه) means "go".**  
> **In `za`, tables don't own your code — fields do.**  
> **Every column is a strongly-typed Go struct that carries its own metadata and behavior without Go struct tags.**

Most Go ORMs model a table as a struct of primitive types (`string`, `int64`) decorated with string struct tags (`gorm:"column:..."`, `db:"..."`, `validate:"..."`) to attach column names, SQL types, defaults, and documentation. Because struct tags are just untyped strings, they can't be type-checked by the compiler, can't hold methods, and can't be reused as standalone domain types.

**`za`** takes a different approach: **each database column is its own strongly-typed Go struct**. Instead of stuffing metadata into Go struct tags, a field expresses its type, identity, and any additional capabilities directly through Go embedding, methods, and optional interfaces—with optional code generation ([`cmd/za-gen`](./cmd/za-gen/field_table_gen.go)) to emit default `FieldName()`, `CustomTableName()`, and `SelectFields()` methods when you don't want to write them by hand.

### Design Goals
- **Safety:** Zero-string, compile-time checked queries and surgical partial updates using field pointers (`&tmplt.Category`, `&item.Qty`) instead of untyped column strings or struct tags.
- **Lower Cognition Overhead (Context Overhead):** Fields are self-contained, reusable domain types that carry their own column name, SQL type, defaults, and methods—eliminating mental context-switching between struct tags and query strings.
- **Lower Binary Size & Faster Compilation:** Minimal reflection and no per-table generated query/client packages. At **100 table structs**, a compiled `za` binary is **10.82 MB** (`7.10 MB` stripped), compared to **17.76 MB** for GORM, **29.34 MB** for Laravel Go, and **44.55 MB** for Ent.

---

## Typed Fields With Additional Capabilities — Without Go Struct Tags

When every field is its own struct implementing `za.Field`:

1. **Strongly-Typed Field Primitives**  
   Every field embeds a typed `za` base primitive—such as `za.TextFieldVarchar100`, `za.IntegerField`, `za.MoneyAmountField`, `za.DecimalField`, `za.DatetimeField`, `za.PointField`, or `za.ULIDStrField`. This gives the field a concrete Go `Value` type, SQL scanning/binding (`ValuePtr()`, `GetValue()`, `SetStringValue()`), and JSON marshaling out of the box:
   ```go
   type Name struct{ za.TextFieldVarchar100 }
   type Qty struct{ za.IntegerField }
   ```

2. **Attach Additional Metadata & Behavior via Go Methods (No `gotags`)**  
   Because a field is a real Go type rather than a tagged primitive, you can attach any extra metadata or behavior directly to the field using methods and optional interfaces—no string struct tags required:
   - **Column identity:** `FieldName() string` (`za.HasFieldName`)
   - **Custom SQL type & defaults:** `SQLType(*za.DBConnection) string` (`za.HasSQLType`) or `ColumnType(*za.DBConnection) za.DBColumnType` (`za.ColumnTypeI`)
   - **Multi-language / cached columns:** `CacheColumnName(lang string) string` (`za.CacheField`)
   - **Domain logic & validation:** Add any custom methods directly on the field struct, and reuse that exact field type across multiple models:
   ```go
   type Price struct{ za.MoneyAmountField }

   func (*Price) ColumnType(*za.DBConnection) za.DBColumnType {
       return za.DBColumnType{Type: "DECIMAL(12,2)", DefaultValue: "0"}
   }
   func (f *Price) IsPositive() bool { return f.Value.IsPositive() }
   ```
   Compose fields into any model, sharing consistent types, constraints, and domain methods across tables:
   ```go
   type Item struct {
       za.DBItem
       za.Model[*Item]

       Name  Name
       Qty   Qty
       Price Price
   }
   ```

3. **Zero-String, Compile-Time Safe Queries**  
   You never write `"category = ?"` or `"qty"` as untyped strings. You pass the field pointer directly:
   ```go
   q := za.NewQuery(conn, &Item{})
   q.S.WhereEq(&tmplt.Category, "books")
   items, err := za.Get(q)
   ```
   Rename a field or change its type, and the Go compiler catches every broken query immediately.

4. **Direct Field Binding & Surgical Partial Updates**  
   Models expose their field pointers via `SelectFields() []za.Field`, so `za` can scan rows, bind parameters, and update only the specific fields that changed without listing column names or overwriting the whole row:
   ```go
   item.Qty.Value = 42
   err := za.Update(&item, &item.Qty)
   ```

---

## Benchmarks: `za` vs. `GORM` vs. `Ent` vs. `Laravel Go` vs. `raw_sql`

Benchmarked on SQLite (`modernc.org/sqlite`, WAL mode) across a **7-field Standard Model**, a **50-field Wide Model**, **Preload / Sub-Item Relations** (100 parents x 10 children), and **Binary Size Scaling (1 to 100 table structs)** in [`za_comparison`](./za_comparison) *(benchmark code was written completely by AI)*:

![Go ORM Benchmark Comparison](./za_comparison/benchmark_comparison.jpg)

### Highlights
- **Beats GORM, Ent & Laravel Go on writes and wide-model updates:** On the 50-field Wide Model, single-field `za.Update` runs in **32.5 µs** (`1.03x` of `raw_sql`), compared to `45.5 µs` for GORM, `86.4 µs` for Laravel Go, and `193.1 µs` for Ent.
- **Lower memory & allocation footprint:** Across 1,000-row scans (`Select All`), `za` allocates less memory than Ent, GORM, and Laravel Go (`485.5 KB` vs. `620.6 KB` Ent, `659.0 KB` Laravel Go, `724.9 KB` GORM on the 7-field model).
- **Fast, zero-reflection preloading & sub-item loading:** Across 100 parents and 1,000 children, `za.Preload` (**3.22 ms**) and `za.PreloadChildren` (**3.30 ms**) match Ent (`3.17 ms` / `3.32 ms`) and Laravel Go (`2.99 ms` / `3.37 ms`) with lower memory (`650.5 KB` / `595.2 KB` vs. `1.05 MB` / `1.17 MB` for Laravel Go) and beat GORM (`4.84 ms` / `4.75 ms`).
- **Tiny binary size scaling up to 100 tables:** Adding 100 table structs adds only **+0.50 MB** (`+0.38 MB` stripped) to a `za` binary (**10.82 MB** / **7.10 MB** stripped), compared to **17.76 MB** for GORM, **29.34 MB** (`+11.21 MB`) for Laravel Go, and **44.55 MB** (`+23.67 MB`) for Ent.
- **2.16x less code than `raw_sql` with zero untyped args:** Across the 6 Wide50 operations, `za` takes **80 LOC** with **0 untyped/positional arguments**, versus **158 LOC** and **100+ positional `Scan`/SQL args** in `raw_sql`.

---

## Core Capabilities

- **Dual-Database Support:** MySQL / MariaDB (`go-sql-driver/mysql`) and SQLite (`modernc.org/sqlite` with automatic WAL mode and serialized write pooling).
- **Automatic Schema Migration:** `conn.CreateOrUpdateTable(...)` creates missing tables, adds new columns (`ALTER TABLE ... ADD COLUMN`), creates declarative indexes, and supports SQLite FTS5 virtual tables.
- **Selectable Primary Key Strategies (Build Tags):**
  - `ulidstr` — 27-character lexicographically sortable ULID strings
  - `ulid` — 16-byte binary ULIDs (`github.com/oklog/ulid/v2`)
  - `int` — Auto-increment `int64` keys
- **Rich Built-in Field Primitives:** `TextField`, `TextFieldVarchar10/25/100`, `IntegerField`, `TinyIntField`, `MoneyAmountField`, `DecimalField` (`shopspring/decimal`), `DatetimeField`, `TimeField`, `TimestampField`, `PointField` / `GeometryFld` (spatial `POINT`), and multi-language cached columns (`CacheField`).
- **Eager Loading & Joins:** Batched `IN (...)` preloading (`TableJoinI`) to eliminate N+1 queries.
- **Standalone Go Module:** `za` (`za`) has zero dependencies on the rest of `maha-go` and can be imported independently.

---

## Getting Started

### 1. Define Field Structs (First-Class Citizens)

In `za`, you start by defining each column as its own reusable struct embedding a typed `za` field primitive (`TextFieldVarchar100`, `IntegerField`, `MoneyAmountField`, `DatetimeField`, etc.):

```go
package main

import (
	"log"
	"za"
)

type Name struct{ za.TextFieldVarchar100 }
type Category struct{ za.TextFieldVarchar100 }
type Qty struct{ za.IntegerField }

// Foreign-key field referencing another model with lazy & eager loading support
type CustomerID struct{ za.ForeignKeyItemField[*Customer] }
```

Because each field is a real Go type, you can share `Category` or `Name` across multiple models, attach custom methods, and get automatic JSON marshaling support.

### 2. Compose Models From Fields

Embed `za.DBItem` (provides `ID`, `CreatedAt`, `UpdatedAt`) and `za.Model[*T]`, then return field pointers from `SelectFields()` so `za` can scan and bind each field directly:

```go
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

### 3. Connect & Auto-Migrate

`za` supports both **SQLite** and **MySQL/MariaDB** through `za.DBConnection`:

```go
// SQLite (automatically enables WAL mode & safe write pooling)
// Pass Logger (or Loggers{Error, SQL, Debug, Performance}) to enable logging; nil is silent.
conn := za.NewDBConnection(&za.DBConnection{
	DBName:   "app_db",
	IsSQLite: true,
	// Logger: myLogger,
})
if err := conn.ConnectSQLitePath("."); err != nil {
	log.Fatal(err)
}
defer conn.Close()

// Create the table if missing, or ALTER TABLE ADD COLUMN for new fields
if err := conn.CreateOrUpdateTable(za.TableName(&Product{}), &Product{}); err != nil {
	log.Fatal(err)
}
```

### 4. CRUD & Type-Safe Queries

#### Insert (Single & Batch)
```go
// Single insert (auto-generates ULID primary key & timestamps)
p := Product{}
p.Name.Value = "Mechanical Keyboard"
p.Category.Value = "electronics"
p.Qty.Value = 10
if err := za.InsertFull(conn, &p); err != nil {
	log.Fatal(err)
}

// Multi-row batch insert
batch := []*Product{&p1, &p2, &p3}
err := za.InsertNewMany(conn, batch, func(item *Product) []za.Field {
	return []za.Field{&item.Name, &item.Category, &item.Qty}
}, "", nil)
```

#### Query, Filter, Order & Paginate
```go
tmplt := &Product{}
q := za.NewQuery(conn, tmplt)
q.S.WhereEq(&tmplt.Category, "electronics")
q.S.Where(&tmplt.Qty, za.OpGt, 0)
q.S.OrderBy(&tmplt.Qty, za.OrderDesc)
q.S.Limit = 20

// Fetch slice
items, err := za.Get(q)

// Fetch single record or lookup by primary key
first, err := za.First(q)
byID, err := za.GetByID(za.NewQuery(conn, &Product{}), p.GetID())
```

#### Surgical Partial Updates
Update only the specific fields that changed—no string column names, no full-row overwrite:
```go
p.Qty.Value = 25
if err := za.Update(&p, &p.Qty); err != nil {
	log.Fatal(err)
}
```

#### Delete
```go
// Delete a single record by primary key
if err := za.Delete(&p); err != nil {
	log.Fatal(err)
}

// Or delete matching rows from a query
delQ := za.NewQuery(conn, tmplt)
delQ.S.WhereEq(&tmplt.Category, "archived")
if err := za.DeleteQuery(delQ.S); err != nil {
	log.Fatal(err)
}
```

#### Stream Large Result Sets in Batches
```go
// Offset pagination
err := za.ForEachBatch(za.NewQuery(conn, &Product{}), 500, func(batch []*Product) {
	for _, item := range batch {
		_ = item.Name.Value
	}
})

// O(N) keyset cursor pagination
err = za.ForEachKeyset(za.NewQuery(conn, &Product{}), 500, func(batch []*Product) error {
	for _, item := range batch {
		_ = item.Name.Value
	}
	return nil
})
```

#### Foreign Keys & Zero-Reflection Eager Loading (`ForeignKeyItemField`)
Embed `za.ForeignKeyItemField[PT]` for strongly-typed foreign keys that support both lazy loading (`GetRelatedItem`) and batched `IN (...)` eager loading (`za.Preload`):
```go
type CustomerID struct{ za.ForeignKeyItemField[*Customer] }

// Lazy-load the related parent record (cached on the field)
customer, err := order.Customer.GetRelatedItem(conn)

// Or eager-load parents and child sub-items in batched queries (via AfterSelectErr)
q := za.NewQuery(conn, &Order{})
q = za.Preload(q, func(o *Order) za.RelationField { return &o.Customer })
q = za.PreloadChildren(q, &OrderItem{},
	func(c *OrderItem) za.PrimaryFieldI { return &c.OrderID },
	func(o *Order, c *OrderItem) { o.Items = append(o.Items, c) },
)
orders, err := za.Get(q)
// Access preloaded parent: orders[0].Customer.GetItem().(*Customer)
```

#### Context & Transactions
```go
err := conn.WithTx(ctx, func(tx *sql.Tx) error {
	q := za.WithContext(za.NewQuery(conn, &Product{}), ctx)
	q.S.SetTx(tx)
	item, err := za.First(q)
	if errors.Is(err, za.ErrNotFound) {
		return nil
	}
	return err
})
```

### 5. Optional Code Generation (`field_table_gen.go`)

`za` includes [`cmd/za-gen/field_table_gen.go`](./cmd/za-gen/field_table_gen.go) to automatically generate:
- Default `FieldName() string` (lowercased struct name) for structs embedding `za` primitive fields.
- Default `CustomTableName() string` (lowercased struct name) and `SelectFields() []za.Field` for structs embedding `za.DBItem`.

Any method you already define manually on a field or table struct is preserved and skipped by the generator.

Run it against your module directory:

```bash
# From za/cmd/za-gen:
GOWORK=off go run . -dir /path/to/your/module

# Or directly by module path (with optional flags):
go run za/cmd/za-gen -dir . -tags ulidstr -out za_fields_tables_gen.go
```

Flags:
- `-dir`: Target module or workspace directory to scan (default `.`, locates nearest `go.work` or `go.mod`).
- `-tags`: Comma-separated build tags passed to `go/packages` (default `ulidstr`).
- `-out`: Output filename generated per package (default `za_fields_tables_gen.go`).
- `-buildtag`: Optional `//go:build` tag to emit at the top of generated files.

### 6. Build & Run

`za` selects its primary key strategy at compile time via Go build tags (`ulidstr` is standard):

```bash
go test -tags=ulidstr ./...
```
