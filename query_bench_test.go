package za_test

import (
	"database/sql"
	"fmt"
	"za"
	"testing"
)

type benchNameFld struct{ za.TextFieldVarchar100 }

func (benchNameFld) FieldName() string { return "name" }

type benchCategoryFld struct{ za.TextFieldVarchar100 }

func (benchCategoryFld) FieldName() string { return "category" }

type benchQtyFld struct{ za.IntegerField }

func (benchQtyFld) FieldName() string { return "qty" }

type benchNotesFld struct{ za.TextField }

func (benchNotesFld) FieldName() string { return "notes" }

// benchItem is a self-contained ORM model used for query benchmarks against in-memory SQLite.
type benchItem struct {
	za.DBItem
	za.Model[*benchItem]

	Name     benchNameFld
	Category benchCategoryFld
	Qty      benchQtyFld
	Notes    benchNotesFld
}

func (d *benchItem) CustomTableName() string {
	return "bench_item"
}

func (d *benchItem) TableJoin() []za.TableJoinI {
	return nil
}

func (d *benchItem) GetName(item za.DBItemI, lang string) string {
	return d.Name.Value
}

func (d *benchItem) NewInstance() *benchItem {
	return &benchItem{}
}

func (d *benchItem) SelectFields() []za.Field {
	return []za.Field{
		&d.ID,
		&d.CreatedAt,
		&d.UpdatedAt,
		&d.Name,
		&d.Category,
		&d.Qty,
		&d.Notes,
	}
}

// benchRawRow mirrors benchItem columns for plain database/sql scanning.
type benchRawRow struct {
	IDField     za.PrimaryFieldType
	SisNith  string
	SmwnNith string
	Name     string
	Category string
	Qty      int64
	Notes    string
}

func setupBenchDB(b *testing.B, rowCount int) (*za.DBConnection, za.PrimaryFieldType) {
	b.Helper()

	conn := za.NewDBConnection(&za.DBConnection{
		DBName:     "bench_db",
		IsSQLite: true,
	})
	conn.ConnectSQLitePath(b.TempDir())
	b.Cleanup(func() {
		conn.Close()
	})
	db := conn.SQLDB

	if err := conn.CreateOrUpdateTable(za.TableName(&benchItem{}), &benchItem{}); err != nil {
		b.Fatal(err)
	}

	tx, err := db.Begin()
	if err != nil {
		b.Fatal(err)
	}

	var targetID za.PrimaryFieldType
	for i := 0; i < rowCount; i++ {
		item := benchItem{}
		item.Name.Value = fmt.Sprintf("item_%04d", i)
		item.Category.Value = fmt.Sprintf("cat_%d", i%10)
		item.Qty.Value = int64(i * 3)
		item.Notes.Value = "benchmark row payload"

		if err := za.InsertFullTx(conn, &item, tx); err != nil {
			_ = tx.Rollback()
			b.Fatal(err)
		}
		if i == rowCount/2 {
			targetID = item.GetID()
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatal(err)
	}

	return conn, targetID
}

func scanRawRows(rows *sql.Rows, capHint int) ([]benchRawRow, error) {
	defer rows.Close()

	items := make([]benchRawRow, 0, capHint)
	for rows.Next() {
		var row benchRawRow
		if err := rows.Scan(&row.IDField, &row.SisNith, &row.SmwnNith, &row.Name, &row.Category, &row.Qty, &row.Notes); err != nil {
			return nil, err
		}
		items = append(items, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func runSQLSelectBench(b *testing.B, rowCount, expectedRows int, query string, args ...any) {
	b.Helper()
	conn, _ := setupBenchDB(b, rowCount)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rows, err := conn.SQLDB.Query(query, args...)
		if err != nil {
			b.Fatal(err)
		}
		items, err := scanRawRows(rows, expectedRows)
		if err != nil {
			b.Fatal(err)
		}
		if len(items) != expectedRows {
			b.Fatalf("expected %d rows, got %d", expectedRows, len(items))
		}
	}
}

// BenchmarkSQL_Select1000 benchmarks fetching 1000 rows using standard database/sql.
func BenchmarkSQL_Select1000(b *testing.B) {
	const query = "SELECT gana, sis_nith, smwn_nith, name, category, qty, notes FROM bench_item LIMIT 1000"
	runSQLSelectBench(b, 1000, 1000, query)
}

// BenchmarkZA_NewQuery_1000 benchmarks fetching 1000 rows using za.NewQuery.
func BenchmarkZA_NewQuery_1000(b *testing.B) {
	conn, _ := setupBenchDB(b, 1000)
	tmplt := &benchItem{}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sel := za.NewQuery(conn, tmplt)
		sel.S.Limit = 1000
		items, err := za.Get(sel)
		if err != nil {
			b.Fatal(err)
		}
		if len(items) != 1000 {
			b.Fatalf("expected 1000 rows, got %d", len(items))
		}
	}
}

// BenchmarkZA_Get2_1000 benchmarks fetching 1000 rows using za.NewQuery and za.Get2.
func BenchmarkZA_Get2_1000(b *testing.B) {
	conn, _ := setupBenchDB(b, 1000)
	tmplt := &benchItem{}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sel := za.NewQuery(conn, tmplt)
		sel.S.Limit = 1000
		items := za.Get2(sel)
		if len(items) != 1000 {
			b.Fatalf("expected 1000 rows, got %d", len(items))
		}
	}
}

// BenchmarkSQL_SelectFiltered benchmarks a filtered WHERE query using standard database/sql.
func BenchmarkSQL_SelectFiltered(b *testing.B) {
	const query = "SELECT gana, sis_nith, smwn_nith, name, category, qty, notes FROM bench_item WHERE category = ? LIMIT 100"
	runSQLSelectBench(b, 1000, 100, query, "cat_3")
}

// BenchmarkZA_NewQuery_Filtered benchmarks a filtered WHERE query using za.NewQuery.
func BenchmarkZA_NewQuery_Filtered(b *testing.B) {
	conn, _ := setupBenchDB(b, 1000)
	tmplt := &benchItem{}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sel := za.NewQuery(conn, tmplt)
		sel.S.Limit = 100
		sel.S.WhereEq(&tmplt.Category, "cat_3")
		items, err := za.Get(sel)
		if err != nil {
			b.Fatal(err)
		}
		if len(items) != 100 {
			b.Fatalf("expected 100 rows, got %d", len(items))
		}
	}
}

// BenchmarkSQL_SelectByPK benchmarks a single-row primary key lookup using standard database/sql.
func BenchmarkSQL_SelectByPK(b *testing.B) {
	conn, targetID := setupBenchDB(b, 1000)
	const query = "SELECT gana, sis_nith, smwn_nith, name, category, qty, notes FROM bench_item WHERE gana = ? LIMIT 1"

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var row benchRawRow
		err := conn.SQLDB.QueryRow(query, targetID).Scan(
			&row.IDField, &row.SisNith, &row.SmwnNith, &row.Name, &row.Category, &row.Qty, &row.Notes,
		)
		if err != nil {
			b.Fatal(err)
		}
		if row.IDField != targetID {
			b.Fatalf("expected id %v, got %v", targetID, row.IDField)
		}
	}
}

// BenchmarkZA_NewQuery_ByPK benchmarks a single-row primary key lookup using za.NewQuery.
func BenchmarkZA_NewQuery_ByPK(b *testing.B) {
	conn, targetID := setupBenchDB(b, 1000)
	tmplt := &benchItem{}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sel := za.NewQuery(conn, tmplt)
		sel.S.WhereEq(&tmplt.ID, targetID)
		item, err := za.First(sel)
		if err != nil {
			b.Fatal(err)
		}
		if item.GetID() != targetID {
			b.Fatalf("expected id %v, got %v", targetID, item.GetID())
		}
	}
}

// benchItemReflect mirrors benchItem but relies on za.Model[*benchItemReflect].NewInstance() (reflect).
type benchItemReflect struct {
	za.DBItem
	za.Model[*benchItemReflect]

	Name     benchNameFld
	Category benchCategoryFld
	Qty      benchQtyFld
	Notes    benchNotesFld
}

func (d *benchItemReflect) CustomTableName() string                { return "bench_item" }
func (d *benchItemReflect) TableJoin() []za.TableJoinI             { return nil }
func (d *benchItemReflect) GetName(_ za.DBItemI, _ string) string  { return d.Name.Value }
func (d *benchItemReflect) SelectFields() []za.Field {
	return []za.Field{
		&d.ID,
		&d.CreatedAt,
		&d.UpdatedAt,
		&d.Name,
		&d.Category,
		&d.Qty,
		&d.Notes,
	}
}

var sinkBenchItem any

// BenchmarkNewInstance_Direct benchmarks direct struct allocation via a generated NewInstance() method.
func BenchmarkNewInstance_Direct(b *testing.B) {
	tmplt := &benchItem{}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkBenchItem = tmplt.NewInstance()
	}
}

// BenchmarkNewInstance_Reflect benchmarks reflection-based allocation via za.Model[PT].NewInstance().
func BenchmarkNewInstance_Reflect(b *testing.B) {
	tmplt := &benchItemReflect{}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkBenchItem = tmplt.NewInstance()
	}
}

// BenchmarkZA_Select1000_DirectNewInstance benchmarks fetching 1000 rows using direct NewInstance().
func BenchmarkZA_Select1000_DirectNewInstance(b *testing.B) {
	conn, _ := setupBenchDB(b, 1000)
	tmplt := &benchItem{}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sel := za.NewQuery(conn, tmplt)
		sel.S.Limit = 1000
		items, err := za.Get(sel)
		if err != nil {
			b.Fatal(err)
		}
		if len(items) != 1000 {
			b.Fatalf("expected 1000 items, got %d", len(items))
		}
	}
}

// BenchmarkZA_Select1000_ReflectNewInstance benchmarks fetching 1000 rows using Model[PT].NewInstance() (reflect).
func BenchmarkZA_Select1000_ReflectNewInstance(b *testing.B) {
	conn, _ := setupBenchDB(b, 1000)
	tmplt := &benchItemReflect{}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sel := za.NewQuery(conn, tmplt)
		sel.S.Limit = 1000
		items, err := za.Get(sel)
		if err != nil {
			b.Fatal(err)
		}
		if len(items) != 1000 {
			b.Fatalf("expected 1000 items, got %d", len(items))
		}
	}
}
