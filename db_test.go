package za_test

import (
	"encoding/json"
	"fmt"
	"za"
	"testing"
	"time"
)

type testYawFld struct{ za.TextFieldVarchar100 }

func (testYawFld) FieldName() string { return "yaw" }

type testDwhFld struct{ za.TextFieldVarchar100 }

func (testDwhFld) FieldName() string { return "dwh" }

type testDreFld struct{ za.TextFieldVarchar100 }

func (testDreFld) FieldName() string { return "dre" }

type testSlwrFld struct{ za.TextFieldVarchar100 }

func (testSlwrFld) FieldName() string { return "slwr" }

type testAdmItem struct {
	za.DBItem
	za.Model[*testAdmItem]

	Yaw  testYawFld
	Dwh  testDwhFld
	Dre  testDreFld
	Slwr testSlwrFld
}

func (*testAdmItem) CustomTableName() string             { return "adm_azmeshti_Table" }
func (*testAdmItem) TableJoin() []za.TableJoinI          { return nil }
func (d *testAdmItem) GetName(za.DBItemI, string) string { return d.Yaw.Value }
func (*testAdmItem) NewInstance() *testAdmItem           { return &testAdmItem{} }
func (d *testAdmItem) SelectFields() []za.Field {
	return []za.Field{&d.ID, &d.CreatedAt, &d.UpdatedAt, &d.Yaw, &d.Dwh, &d.Dre, &d.Slwr}
}

func testSQLiteConn(tb testing.TB) *za.DBConnection {
	tb.Helper()

	conn := za.NewDBConnection(&za.DBConnection{
		DBName:   "test_db",
		IsSQLite: true,
	})
	conn.ConnectSQLitePath(tb.TempDir())
	tb.Cleanup(func() {
		conn.Close()
	})
	return conn
}

func seedTestItems(b *testing.B, conn *za.DBConnection, count int) {
	b.Helper()

	if err := conn.CreateOrUpdateTable(za.TableName(&testAdmItem{}), &testAdmItem{}); err != nil {
		b.Fatal(err)
	}

	tx, err := conn.SQLDB.Begin()
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < count; i++ {
		item := testAdmItem{}
		item.Yaw.Value = "test"
		item.Dwh.Value = "test"
		item.Dre.Value = "test"
		item.Slwr.Value = "test"
		if err := za.InsertFullTx(conn, &item, tx); err != nil {
			_ = tx.Rollback()
			b.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		b.Fatal(err)
	}
}

// BenchmarkFldwnhReflect benchmarks field discovery via reflection.
func BenchmarkFieldsReflect(b *testing.B) {
	for i := 0; i < b.N; i++ {
		item := testAdmItem{}
		selFields := za.FieldsOfType[za.Field](&item)
		for _, v := range selFields {
			_ = za.FieldName(v)
		}
	}
}

// BenchmarkFldwnhChargy benchmarks field discovery via code-generated Takl_brkhe methods.
func BenchmarkFieldsFactory(b *testing.B) {
	for i := 0; i < b.N; i++ {
		item := testAdmItem{}
		selFields := item.SelectFields()
		for _, v := range selFields {
			_ = za.FieldName(v)
		}
	}
}

// BenchmarkRa2 benchmarks selecting 1000 rows using NewQuery/Ra2.
func BenchmarkMustGet(b *testing.B) {
	conn := testSQLiteConn(b)
	seedTestItems(b, conn, 1000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sel := za.NewQuery(conn, &testAdmItem{})
		sel.S.Limit = 1000
		items := za.MustGet(sel)

		if len(items) != 1000 {
			b.Fatal("1000 ndi")
		}
	}
}

// BenchmarkRaSadh benchmarks selecting 1000 rows using raw database/sql Query and Scan.
func BenchmarkGetBasic(b *testing.B) {
	conn := testSQLiteConn(b)
	seedTestItems(b, conn, 1000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		query := "select yaw, dwh, dre, slwr from adm_azmeshti_Table limit 1000"
		rows, err := conn.SQLDB.Query(query)
		if err != nil {
			b.Fatal(err)
		}

		items := []testAdmItem{}
		for rows.Next() {
			var item testAdmItem
			if err := rows.Scan(&item.Yaw.Value, &item.Dwh.Value, &item.Dre.Value, &item.Slwr.Value); err != nil {
				_ = rows.Close()
				b.Fatal(err)
			}
			items = append(items, item)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			b.Fatal(err)
		}
		_ = rows.Close()
	}

}

// BenchmarkRa benchmarks selecting 1000 rows using NewQuery/Get2.
func BenchmarkGet(b *testing.B) {
	conn := testSQLiteConn(b)
	seedTestItems(b, conn, 1000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sel := za.NewQuery(conn, &testAdmItem{})
		sel.S.Limit = 1000
		items := za.Get2(sel)

		if len(items) != 1000 {
			b.Fatal("1000 ndi")
		}
	}
}

// BenchmarkRa3 benchmarks selecting 1000 rows using NewQuery/Get3.
func BenchmarkGet3(b *testing.B) {
	conn := testSQLiteConn(b)
	seedTestItems(b, conn, 1000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sel := za.NewQuery(conn, &testAdmItem{})
		sel.S.Limit = 1000
		items := za.Get3(sel)

		if len(items) != 1000 {
			b.Fatal("1000 ndi")
		}
	}
}

// BenchmarkAchwl benchmarks inserting rows with za.NwyWachwhPwrh.
func BenchmarkInsert(b *testing.B) {

	conn := testSQLiteConn(b)

	if err := conn.CreateOrUpdateTable(za.TableName(&testAdmItem{}), &testAdmItem{}); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		item := testAdmItem{}
		item.Yaw.Value = "test"
		item.Dwh.Value = "test"
		item.Dre.Value = "test"
		item.Slwr.Value = "test"
		if err := za.InsertFull(conn, &item); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkSmwl benchmarks updating rows with za.Update4.
func BenchmarkUpdate(b *testing.B) {

	conn := testSQLiteConn(b)

	if err := conn.CreateOrUpdateTable(za.TableName(&testAdmItem{}), &testAdmItem{}); err != nil {
		b.Fatal(err)
	}

	item := testAdmItem{}
	item.Yaw.Value = "test"
	item.Dwh.Value = "test"
	item.Dre.Value = "test"
	item.Slwr.Value = "test"
	if err := za.InsertFull(conn, &item); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		item.Yaw.Value = "test2"
		if err := za.Update4(&item, func(t *testAdmItem) []za.Field {
			return []za.Field{
				&t.Yaw,
				&t.Dwh,
				&t.Dre,
				&t.Slwr,
			}
		}, nil, false, false); err != nil {
			b.Fatal(err)
		}
	}
}

// TestAchwlSqlite tests table creation, insertion, and querying against SQLite.
func TestInsertSQLite(t *testing.T) {
	sqliteConn := za.NewDBConnection(&za.DBConnection{
		DBName:   "maha_db", // sqlite
		IsSQLite: true,
	})
	sqliteConn.ConnectSQLitePath(t.TempDir())
	defer sqliteConn.Close()
	testConnInsert(sqliteConn, t)
}

// TestAchwl tests table creation, insertion, and querying against an in-memory SQLite connection.
func TestInsert(t *testing.T) {

	conn := testSQLiteConn(t)

	testConnInsert(conn, t)
}

// TestSmwl tests inserting, updating, and reading back a record via za.Update and PhIDRa.
func TestUpdate(t *testing.T) {

	conn := testSQLiteConn(t)

	if err := conn.CreateOrUpdateTable(za.TableName(&testAdmItem{}), &testAdmItem{}); err != nil {
		t.Fatal(`Table jwr nshw`, err)
	}

	a := testAdmItem{}
	a.Yaw.Value = "123"

	err := za.InsertFull(conn, &a)
	if err != nil {
		t.Fatal(`nwy wanh chawh`, err)
	}

	a.Yaw.Value = "test"

	err = za.Update(&a, &a.Yaw)
	if err != nil {
		t.Fatal(`smwn wnshw`, err)
	}

	item, err := za.GetByID(za.NewQuery(conn, &testAdmItem{}), a.GetID())
	if err != nil || item == nil {
		t.Fatal(`nwy wanh chawh`, err)
	}

	if item.Yaw.Value != a.Yaw.Value {
		t.Fatal("smwn ndh shwy")
	}
}

// test_mcon_achwl verifies table creation, insertion, and selection on mcon.
func testConnInsert(conn *za.DBConnection, t *testing.T) {

	err := conn.CreateOrUpdateTable(za.TableName(&testAdmItem{}), &testAdmItem{})
	if err != nil {
		t.Fatal(`Table jwr nshw`, err)
	}

	a := testAdmItem{}
	a.Yaw.Value = "123"

	err = za.InsertFull(conn, &a)
	if err != nil {
		t.Fatal(`nwy wanh chawh`, err)
	}

	_, err = za.Get(za.NewQuery(conn, &testAdmItem{}))

	if err != nil {
		t.Fatal(`takl kar nh kwi`, err)
	}
}

// --- Self-contained test models ---

type testTitleFld struct{ za.TextFieldVarchar100 }

func (testTitleFld) FieldName() string { return "title" }

type testCodeFld struct{ za.TextFieldVarchar25 }

func (testCodeFld) FieldName() string { return "code" }

type testCategoryFld struct{ za.TextFieldVarchar100 }

func (testCategoryFld) FieldName() string { return "category" }

type testQtyFld struct{ za.IntegerField }

func (testQtyFld) FieldName() string { return "qty" }

type testFlagFld struct{ za.TinyIntField }

func (testFlagFld) FieldName() string { return "flag" }

type testDayFld struct{ za.DateField }

func (testDayFld) FieldName() string { return "day" }

type testWhenFld struct{ za.DatetimeField }

func (testWhenFld) FieldName() string { return "when_dt" }

type testNotesFld struct{ za.TextField }

func (testNotesFld) FieldName() string { return "notes" }

type testExtraFld struct{ za.TextFieldVarchar100 }

func (testExtraFld) FieldName() string { return "extra" }

type testParentFKFld struct {
	za.ForeignKeyItemField[*testParent]
}

func (testParentFKFld) FieldName() string { return "parent_id" }

type testParent struct {
	za.DBItem
	za.Model[*testParent]

	Title    testTitleFld
	Children za.TableJoinSimple[testItem, *testItem]
}

func (d *testParent) CustomTableName() string               { return "test_parent" }
func (d *testParent) TableJoin() []za.TableJoinI            { return nil }
func (d *testParent) GetName(_ za.DBItemI, _ string) string { return d.Title.Value }
func (d *testParent) NewInstance() *testParent              { return &testParent{} }
func (d *testParent) SelectFields() []za.Field {
	return []za.Field{&d.ID, &d.CreatedAt, &d.UpdatedAt, &d.Title}
}

type testItem struct {
	za.DBItem
	za.Model[*testItem]

	Title    testTitleFld
	Code     testCodeFld
	Category testCategoryFld
	Qty      testQtyFld
	Flag     testFlagFld
	Day      testDayFld
	WhenDt   testWhenFld
	Notes    testNotesFld
	ParentID testParentFKFld
}

func (d *testItem) CustomTableName() string               { return "test_item" }
func (d *testItem) TableJoin() []za.TableJoinI            { return nil }
func (d *testItem) GetName(_ za.DBItemI, _ string) string { return d.Title.Value }
func (d *testItem) NewInstance() *testItem                { return &testItem{} }
func (d *testItem) TableIndexes(_ *za.DBConnection) []za.Index {
	return []za.Index{
		{Name: "idx_test_item_cat", Type: "INDEX", Columns: []za.Field{&d.Category}},
	}
}
func (d *testItem) SelectFields() []za.Field {
	return []za.Field{
		&d.ID,
		&d.CreatedAt,
		&d.UpdatedAt,
		&d.Title,
		&d.Code,
		&d.Category,
		&d.Qty,
		&d.Flag,
		&d.Day,
		&d.WhenDt,
		&d.Notes,
		&d.ParentID,
	}
}

type testParentChildRel struct{}

func (testParentChildRel) JoinFieldMethod(c *testItem) za.PrimaryFieldI {
	return &c.ParentID
}

func (testParentChildRel) ParentChildrenField(p *testParent) za.TableJoinI5[*testItem] {
	return &p.Children
}

type testFTSItem struct {
	za.DBItem
	za.Model[*testFTSItem]

	Title testTitleFld
	Notes testNotesFld
}

func (d *testFTSItem) CustomTableName() string               { return "test_fts_item" }
func (d *testFTSItem) TableJoin() []za.TableJoinI            { return nil }
func (d *testFTSItem) IsSqliteFullTextTable()                {}
func (d *testFTSItem) GetName(_ za.DBItemI, _ string) string { return d.Title.Value }
func (d *testFTSItem) NewInstance() *testFTSItem             { return &testFTSItem{} }
func (d *testFTSItem) SelectFields() []za.Field {
	return []za.Field{&d.Title, &d.Notes}
}
func (d *testFTSItem) AchwlBrkhe() []za.Field {
	return []za.Field{&d.Title, &d.Notes}
}

type testLangTitleFld struct{ za.TextFieldVarchar100 }

func (testLangTitleFld) FieldName() string                  { return "title" }
func (testLangTitleFld) CacheColumnName(lang string) string { return "title_" + lang }

type testMultiLangItem struct {
	za.DBItem
	za.Model[*testMultiLangItem]

	Title testLangTitleFld
}

func (d *testMultiLangItem) CustomTableName() string               { return "test_multilang" }
func (d *testMultiLangItem) TableJoin() []za.TableJoinI            { return nil }
func (d *testMultiLangItem) GetName(_ za.DBItemI, _ string) string { return d.Title.Value }
func (d *testMultiLangItem) NewInstance() *testMultiLangItem       { return &testMultiLangItem{} }
func (d *testMultiLangItem) SelectFields() []za.Field {
	return []za.Field{&d.ID, &d.CreatedAt, &d.UpdatedAt, &d.Title}
}

type testMigV1 struct {
	za.DBItem
	za.Model[*testMigV1]
	Title testTitleFld
}

func (d *testMigV1) CustomTableName() string               { return "test_mig" }
func (d *testMigV1) TableJoin() []za.TableJoinI            { return nil }
func (d *testMigV1) GetName(_ za.DBItemI, _ string) string { return d.Title.Value }
func (d *testMigV1) NewInstance() *testMigV1               { return &testMigV1{} }
func (d *testMigV1) SelectFields() []za.Field              { return []za.Field{&d.ID, &d.Title} }

type testMigV2 struct {
	za.DBItem
	za.Model[*testMigV2]
	Title testTitleFld
	Extra testExtraFld
}

func (d *testMigV2) CustomTableName() string               { return "test_mig" }
func (d *testMigV2) TableJoin() []za.TableJoinI            { return nil }
func (d *testMigV2) GetName(_ za.DBItemI, _ string) string { return d.Title.Value }
func (d *testMigV2) NewInstance() *testMigV2               { return &testMigV2{} }
func (d *testMigV2) SelectFields() []za.Field              { return []za.Field{&d.ID, &d.Title, &d.Extra} }

func setupTestItems(t *testing.T) *za.DBConnection {
	t.Helper()
	conn := testSQLiteConn(t)
	if err := conn.CreateOrUpdateTable(za.TableName(&testParent{}), &testParent{}); err != nil {
		t.Fatal(err)
	}
	if err := conn.CreateOrUpdateTable(za.TableName(&testItem{}), &testItem{}); err != nil {
		t.Fatal(err)
	}
	return conn
}

// TestInsertVariants tests NwyWachwh1, NwyWachwhPwrhIDLri, NwyWachwh7, NwyWachwh8, NwyWachwh9, and NwyWachwhPwrhNolog upsert.
func TestInsertVariants(t *testing.T) {
	conn := setupTestItems(t)

	// NwyWachwh1
	it1 := &testItem{}
	it1.Title.Value = "one"
	it1.Qty.Value = 10
	got1, err := za.InsertFullReturn(conn, it1)
	if err != nil {
		t.Fatalf("NwyWachwh1 failed: %v", err)
	}
	if got1.GetID() == "" || got1.GetDBItemBase().Conn != conn || got1.GetDBItemBase().Table != "test_item" {
		t.Fatalf("expected generated PK and DBConnection/Table metadata, got pk=%q mcon=%v Table=%q", got1.GetID(), got1.GetDBItemBase().Conn, got1.GetDBItemBase().Table)
	}

	// NwyWachwhPwrhIDLri (preset PK)
	presetID := za.NewULIDString()
	it2 := &testItem{}
	it2.ID.Value = presetID
	it2.Title.Value = "preset"
	if err := za.InsertFullWithID(conn, it2); err != nil {
		t.Fatalf("NwyWachwhPwrhIDLri failed: %v", err)
	}
	fetched2, err := za.GetByID(za.NewQuery(conn, &testItem{}), presetID)
	if err != nil || fetched2.Title.Value != "preset" {
		t.Fatalf("PhIDRa preset failed: err=%v, item=%+v", err, fetched2)
	}

	// NwyWachwhPwrhNolog (upsert on existing PK)
	it2.Title.Value = "preset_upserted"
	if err := za.InsertFullNoLog(conn, it2, "en"); err != nil {
		t.Fatalf("NwyWachwhPwrhNolog upsert failed: %v", err)
	}
	fetched2After, err := za.GetByID(za.NewQuery(conn, &testItem{}), presetID)
	if err != nil || fetched2After.Title.Value != "preset_upserted" {
		t.Fatalf("upsert did not update row: err=%v, title=%q", err, fetched2After.Title.Value)
	}

	// NwyWachwh7 (partial fields + generated PK + default fields)
	it7 := &testItem{}
	it7.Title.Value = "partial7"
	if err := za.InsertFields(conn, it7, []za.Field{&it7.Title}); err != nil {
		t.Fatalf("NwyWachwh7 failed: %v", err)
	}
	fetched7, err := za.GetByID(za.NewQuery(conn, &testItem{}), it7.GetID())
	if err != nil || fetched7.Title.Value != "partial7" {
		t.Fatalf("NwyWachwh7 fetch failed: err=%v", err)
	}

	// NwyWachwh8 (partial fields with preset PK)
	it8 := &testItem{}
	it8.ID.Value = za.NewULIDString()
	it8.Title.Value = "partial8"
	if err := za.InsertFieldsWithIDOption(conn, it8, []za.Field{&it8.Title}, false); err != nil {
		t.Fatalf("NwyWachwh8 failed: %v", err)
	}
	fetched8, err := za.GetByID(za.NewQuery(conn, &testItem{}), it8.GetID())
	if err != nil || fetched8.Title.Value != "partial8" {
		t.Fatalf("NwyWachwh8 fetch failed: err=%v", err)
	}

	// NwyWachwh9 (partial fields + generated PK without TlwalAchwlFldwnh)
	it9 := &testItem{}
	it9.Title.Value = "partial9"
	if err := za.InsertFieldsRaw(conn, it9, []za.Field{&it9.Title}); err != nil {
		t.Fatalf("NwyWachwh9 failed: %v", err)
	}
	fetched9, err := za.GetByID(za.NewQuery(conn, &testItem{}), it9.GetID())
	if err != nil || fetched9.Title.Value != "partial9" {
		t.Fatalf("NwyWachwh9 fetch failed: err=%v", err)
	}
}

// TestBatchInsert tests InsertNewMany and InsertNewManhHasIDs.
func TestBatchInsert(t *testing.T) {
	conn := setupTestItems(t)

	batch1 := make([]*testItem, 3)
	for i := range batch1 {
		it := &testItem{}
		it.Title.Value = fmt.Sprintf("batch_%d", i)
		it.Qty.Value = int64(i + 1)
		batch1[i] = it
	}
	if err := za.InsertNewMany(conn, batch1, func(it *testItem) []za.Field {
		return []za.Field{&it.Title, &it.Qty}
	}, "", nil); err != nil {
		t.Fatalf("InsertNewMany failed: %v", err)
	}
	for i, it := range batch1 {
		if it.GetID() == "" {
			t.Fatalf("batch1[%d] missing generated PK", i)
		}
	}

	batch2 := make([]*testItem, 2)
	for i := range batch2 {
		it := &testItem{}
		it.ID.Value = za.NewULIDString()
		it.Title.Value = fmt.Sprintf("hasid_%d", i)
		it.Qty.Value = int64(100 + i)
		batch2[i] = it
	}
	if err := za.InsertNewManyHasIDs(conn, batch2, func(it *testItem) []za.Field {
		return []za.Field{&it.ID, &it.Title, &it.Qty}
	}, "", nil); err != nil {
		t.Fatalf("InsertNewManhHasIDs failed: %v", err)
	}

	cnt, err := za.Count(za.NewQuery(conn, &testItem{}).S)
	if err != nil {
		t.Fatalf("Twkw_shmer_ra failed: %v", err)
	}
	if cnt != 5 {
		t.Fatalf("expected 5 rows, got %d", cnt)
	}
}

// TestTransactions tests NwyWachwhPwrh1, Update3, and SmbalTx commit and rollback behavior.
func TestTransactions(t *testing.T) {
	conn := setupTestItems(t)

	// Rollback case
	txRollback, err := conn.SQLDB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	itRoll := &testItem{}
	itRoll.Title.Value = "rolled_back"
	if err := za.InsertFullTx(conn, itRoll, txRollback); err != nil {
		t.Fatal(err)
	}
	if err := txRollback.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err := za.GetByID(za.NewQuery(conn, &testItem{}), itRoll.GetID()); err == nil {
		t.Fatal("expected rolled back record not to exist")
	}

	// Commit + Update3 + SmbalTx case
	txCommit, err := conn.SQLDB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	itCommit := &testItem{}
	itCommit.Title.Value = "committed"
	if err := za.InsertFullTx(conn, itCommit, txCommit); err != nil {
		_ = txCommit.Rollback()
		t.Fatal(err)
	}
	itCommit.Title.Value = "committed_updated"
	if err := za.Update3(itCommit, func(it *testItem) []za.Field {
		return []za.Field{&it.Title}
	}, txCommit); err != nil {
		_ = txCommit.Rollback()
		t.Fatal(err)
	}

	qInTx := za.NewQuery(conn, &testItem{})
	qInTx.S.SetTx(txCommit)
	qInTx.S.WhereEq(&itCommit.ID, itCommit.GetID())
	inTxItem, err := za.First(qInTx)
	if err != nil || inTxItem.Title.Value != "committed_updated" {
		_ = txCommit.Rollback()
		t.Fatalf("query inside tx failed: err=%v, item=%+v", err, inTxItem)
	}
	if err := txCommit.Commit(); err != nil {
		t.Fatal(err)
	}

	afterCommit, err := za.GetByID(za.NewQuery(conn, &testItem{}), itCommit.GetID())
	if err != nil || afterCommit.Title.Value != "committed_updated" {
		t.Fatalf("after commit fetch failed: err=%v", err)
	}
}

// TestUpdateVariants tests Update, Update1, Update4, and UpdateSelect.
func TestUpdateVariants(t *testing.T) {
	conn := setupTestItems(t)

	it1 := &testItem{}
	it1.Title.Value = "init1"
	it1.Category.Value = "alpha"
	it1.Qty.Value = 5
	if err := za.InsertFull(conn, it1); err != nil {
		t.Fatal(err)
	}

	it2 := &testItem{}
	it2.Title.Value = "init2"
	it2.Category.Value = "alpha"
	it2.Qty.Value = 10
	if err := za.InsertFull(conn, it2); err != nil {
		t.Fatal(err)
	}

	// Update multiple fields
	it1.Title.Value = "upd1"
	it1.Qty.Value = 15
	if err := za.Update(it1, &it1.Title, &it1.Qty); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	got1, err := za.GetByID(za.NewQuery(conn, &testItem{}), it1.GetID())
	if err != nil || got1.Title.Value != "upd1" || got1.Qty.Value != 15 {
		t.Fatalf("Update mismatch: err=%v, got=%+v", err, got1)
	}

	// Update1
	it1.Code.Value = "C-100"
	if err := za.Update1(it1, func(it *testItem) []za.Field {
		return []za.Field{&it.Code}
	}); err != nil {
		t.Fatalf("Update1 failed: %v", err)
	}
	got1b, err := za.GetByID(za.NewQuery(conn, &testItem{}), it1.GetID())
	if err != nil || got1b.Code.Value != "C-100" {
		t.Fatalf("Update1 mismatch: err=%v, code=%q", err, got1b.Code.Value)
	}

	// UpdateSelect (bulk update where category = 'alpha')
	qUpd := za.NewQuery(conn, &testItem{})
	qUpd.S.WhereEq(&it1.Category, "alpha")
	updModel := &testItem{}
	updModel.Category.Value = "beta"
	if err := za.UpdateSelect(qUpd.S, []za.Field{&updModel.Category}); err != nil {
		t.Fatalf("UpdateSelect failed: %v", err)
	}

	qBeta := za.NewQuery(conn, &testItem{})
	qBeta.S.WhereEq(&updModel.Category, "beta")
	betas, err := za.Get(qBeta)
	if err != nil || len(betas) != 2 {
		t.Fatalf("expected 2 beta rows after UpdateSelect, got %d (err=%v)", len(betas), err)
	}
}

// TestDeleteVariants tests Delete, Delete1, RngkrhTakl, and DeleteTable.
func TestDeleteVariants(t *testing.T) {
	conn := setupTestItems(t)

	items := make([]*testItem, 4)
	for i := range items {
		it := &testItem{}
		it.Title.Value = fmt.Sprintf("del_%d", i)
		if i < 2 {
			it.Category.Value = "keep"
		} else {
			it.Category.Value = "drop"
		}
		if err := za.InsertFull(conn, it); err != nil {
			t.Fatal(err)
		}
		items[i] = it
	}

	// Delete single via Delete()
	if err := za.Delete(items[0]); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := za.GetByID(za.NewQuery(conn, &testItem{}), items[0].GetID()); err == nil {
		t.Fatal("expected items[0] to be deleted")
	}

	// Delete single via Delete1()
	if err := za.Delete1(conn, items[1], false); err != nil {
		t.Fatalf("Delete1 failed: %v", err)
	}

	// Bulk delete via RngkrhTakl()
	qDrop := za.NewQuery(conn, &testItem{})
	qDrop.S.WhereEq(&items[2].Category, "drop")
	if err := za.DeleteQuery(qDrop.S); err != nil {
		t.Fatalf("RngkrhTakl failed: %v", err)
	}

	rem, err := za.Count(za.NewQuery(conn, &testItem{}).S)
	if err != nil || rem != 0 {
		t.Fatalf("expected 0 remaining rows, got %d (err=%v)", rem, err)
	}

	// DeleteTable
	if err := za.DeleteTable(conn, za.TableName(&testItem{})); err != nil {
		t.Fatalf("DeleteTable failed: %v", err)
	}
	exists, err := za.TableExists(conn, za.TableName(&testItem{}))
	if err != nil || exists {
		t.Fatalf("expected table to be dropped, exists=%v err=%v", exists, err)
	}
}

// TestQueryBuildersAndExec tests NewQuery, Select3, NewSelectBasic, WithFields, Clone, AfterSelect, First, MustFirst, Get2, Get3, MustGet.
func TestQueryBuildersAndExec(t *testing.T) {
	conn := setupTestItems(t)

	it := &testItem{}
	it.Title.Value = "qb_item"
	it.Notes.Value = "hidden_notes"
	it.Qty.Value = 42
	if err := za.InsertFull(conn, it); err != nil {
		t.Fatal(err)
	}

	// NewQuery + BrkheC + AfterSelect + Kapi
	afterCount := 0
	q := za.NewQuery(conn, &testItem{})
	q = za.WithFields(q, func(t *testItem) []za.Field {
		return []za.Field{&t.ID, &t.Title}
	})
	q = za.AfterSelect(q, func(rows []*testItem) {
		afterCount = len(rows)
	})

	qCopy := za.Clone(q)
	qCopy.S.WhereEq(&it.ID, it.GetID())
	res, err := za.Get(qCopy)
	if err != nil || len(res) != 1 {
		t.Fatalf("Ra failed: err=%v len=%d", err, len(res))
	}
	if res[0].Title.Value != "qb_item" || res[0].Notes.Value != "" {
		t.Fatalf("BrkheC projection mismatch: %+v", res[0])
	}
	if afterCount != 1 {
		t.Fatalf("expected AfterSelect to run with 1 row, got %d", afterCount)
	}

	// YwRa / YwRa3 / Get2 / Get3 / Ra2
	if one, err := za.First(za.NewQuery(conn, &testItem{})); err != nil || one.GetID() != it.GetID() {
		t.Fatalf("YwRa failed: err=%v", err)
	}
	if one3 := za.MustFirst(za.NewQuery(conn, &testItem{})); one3.GetID() != it.GetID() {
		t.Fatalf("YwRa3 failed")
	}
	if len(za.Get2(za.NewQuery(conn, &testItem{}))) != 1 {
		t.Fatal("Get2 expected 1 row")
	}
	if len(za.Get3(za.NewQuery(conn, &testItem{}))) != 1 {
		t.Fatal("Get3 expected 1 row")
	}
	if len(za.MustGet(za.NewQuery(conn, &testItem{}))) != 1 {
		t.Fatal("Ra2 expected 1 row")
	}

	// Select3 (*Select)
	s3 := za.Select3[testItem](conn)
	s3Items, err := s3.Get()
	if err != nil || len(s3Items) != 1 {
		t.Fatalf("Select3.Ra failed: err=%v len=%d", err, len(s3Items))
	}

	// NewSelectBasic
	sb := za.NewSelectBasic(conn, &testItem{})
	sb.WhereEqSadh(&it.ID, it.GetID())
	basicRows := sb.GetBasic()
	if len(basicRows) != 1 {
		t.Fatalf("NewSelectBasic.GetBasic expected 1 row, got %d", len(basicRows))
	}
	if sb.GetByIDBasic(it.GetID()) == nil {
		t.Fatal("PhIDRaSadh returned nil")
	}
}

// TestWhereClausesAndOrdering tests Chrthh, Chrthh2, WhereIn, WhereMany, ChrthhSQL, Awdwn, OrderClear, Limit, and Panh.
func TestWhereClausesAndOrdering(t *testing.T) {
	conn := setupTestItems(t)

	seed := []struct {
		title string
		cat   string
		qty   int64
	}{
		{"apple", "fruit", 10},
		{"banana", "fruit", 20},
		{"carrot", "veg", 30},
		{"date", "fruit", 40},
	}
	for _, s := range seed {
		it := &testItem{}
		it.Title.Value = s.title
		it.Category.Value = s.cat
		it.Qty.Value = s.qty
		if err := za.InsertFull(conn, it); err != nil {
			t.Fatal(err)
		}
	}

	tmpl := &testItem{}

	// Chrthh with > and LIKE
	q1 := za.NewQuery(conn, tmpl)
	q1.S.Where(&tmpl.Qty, ">", 15)
	q1.S.Where(&tmpl.Title, "LIKE", "%a%")
	q1.S.OrderBy(&tmpl.Qty, za.Descending)
	r1, err := za.Get(q1)
	if err != nil {
		t.Fatal(err)
	}
	// Matching > 15 and containing 'a': date(40), carrot(30), banana(20)
	if len(r1) != 3 || r1[0].Title.Value != "date" || r1[2].Title.Value != "banana" {
		t.Fatalf("unexpected Chrthh/Order DESC results: %+v", r1)
	}

	// OrderClear
	q1.S.OrderClear(&tmpl.Qty, za.Ascending)
	r1Asc, err := za.Get(q1)
	if err != nil || r1Asc[0].Title.Value != "banana" {
		t.Fatalf("OrderClear ASC failed: err=%v", err)
	}

	// WhereIn
	qIn := za.NewQuery(conn, tmpl)
	qIn.S.AddWhere(&za.WhereIn[string]{
		Field:    &tmpl.Title,
		Operator: "IN",
		Value:    []string{"apple", "carrot"},
	})
	rIn, err := za.Get(qIn)
	if err != nil || len(rIn) != 2 {
		t.Fatalf("WhereIn failed: err=%v len=%d", err, len(rIn))
	}

	// WhereMany (ANY / OR)
	qOr := za.NewQuery(conn, tmpl)
	qOr.S.AddWhere(&za.WhereMany{
		Type: za.ANY,
		SubWhere: []za.WhereI{
			za.Where{Left: &tmpl.Title, Op: "=", Value: "apple"},
			za.Where{Left: &tmpl.Qty, Op: "=", Value: 40},
		},
	})
	rOr, err := za.Get(qOr)
	if err != nil || len(rOr) != 2 {
		t.Fatalf("WhereMany ANY failed: err=%v len=%d", err, len(rOr))
	}

	// ChrthhSQL
	qSql := za.NewQuery(conn, tmpl)
	qSql.S.AddWhere(za.WhereSQL{Sql: "qty BETWEEN ? AND ?", Args: []any{15, 35}})
	rSql, err := za.Get(qSql)
	if err != nil || len(rSql) != 2 {
		t.Fatalf("ChrthhSQL failed: err=%v len=%d", err, len(rSql))
	}

	// Chrthh2 (equality from field's current value)
	matchTmpl := &testItem{}
	matchTmpl.Category.Value = "veg"
	qC2 := za.NewQuery(conn, matchTmpl)
	qC2.S.WhereFieldEq(&matchTmpl.Category)
	rC2, err := za.Get(qC2)
	if err != nil || len(rC2) != 1 || rC2[0].Title.Value != "carrot" {
		t.Fatalf("Chrthh2 failed: err=%v len=%d", err, len(rC2))
	}

	// Limit + Panh (1-indexed page)
	qPage := za.NewQuery(conn, tmpl)
	qPage.S.OrderBy(&tmpl.Qty, za.Ascending)
	qPage.S.Limit = 2
	qPage.S.Page = 2
	rPage, err := za.Get(qPage)
	if err != nil || len(rPage) != 2 || rPage[0].Title.Value != "carrot" || rPage[1].Title.Value != "date" {
		t.Fatalf("Pagination failed: err=%v rows=%+v", err, rPage)
	}
}

// TestAggregatesGroupingAndCounts tests Grwp, Chelri, AggregateField, Twkw_shmer_ra, PanwShmerRa, and ZangriArzshtwnhRa.
func TestAggregatesGroupingAndCounts(t *testing.T) {
	conn := setupTestItems(t)

	rows := []struct {
		cat string
		qty int64
	}{
		{"A", 10},
		{"A", 15},
		{"B", 5},
		{"C", 30},
	}
	for i, r := range rows {
		it := &testItem{}
		it.Title.Value = fmt.Sprintf("item_%d", i)
		it.Category.Value = r.cat
		it.Qty.Value = r.qty
		if err := za.InsertFull(conn, it); err != nil {
			t.Fatal(err)
		}
	}

	tmpl := &testItem{}

	// Grouped query with GROUP BY and ORDER BY
	qGrp := za.NewQuery(conn, tmpl)
	qGrp = za.WithFields(qGrp, func(it *testItem) []za.Field {
		return []za.Field{
			&it.Category,
		}
	})
	qGrp.S.GroupBy(za.QueryGroup{Fields: []za.Field{&tmpl.Category}})
	qGrp.S.OrderBy(&tmpl.Category, za.Ascending)

	grpRes, err := za.Get(qGrp)
	if err != nil || len(grpRes) != 3 {
		t.Fatalf("grouped Ra failed: err=%v len=%d", err, len(grpRes))
	}
	if grpRes[0].Category.Value != "A" {
		t.Fatalf("expected first group A, got cat=%q", grpRes[0].Category.Value)
	}

	// Twkw_shmer_ra on grouped query
	grpCount, err := za.Count(qGrp.S)
	if err != nil || grpCount != 3 {
		t.Fatalf("grouped Twkw_shmer_ra expected 3, got %d (err=%v)", grpCount, err)
	}

	// HAVING (Chelri)
	qHaving := za.NewQuery(conn, tmpl)
	qHaving = za.WithFields(qHaving, func(it *testItem) []za.Field {
		return []za.Field{
			&it.Category,
		}
	})
	qHaving.S.GroupBy(za.QueryGroup{Fields: []za.Field{&tmpl.Category}})
	qHaving.S.Having(za.WhereSQL{Sql: "SUM(qty) >= ?", Args: []any{25}})
	havingRes, err := za.Get(qHaving)
	if err != nil || len(havingRes) != 2 {
		t.Fatalf("HAVING query expected 2 groups (A=25, C=30), got %d (err=%v)", len(havingRes), err)
	}

	// PanwShmerRa / PanwShmerRa1
	qPage := za.NewQuery(conn, tmpl)
	qPage.S.Limit = 3
	if pages := za.GetPageCount(qPage.S); pages != 2 {
		t.Fatalf("PanwShmerRa expected 2 pages for 4 rows with limit 3, got %d", pages)
	}
	if pages1 := za.CalcPageCount(qPage.S, 7); pages1 != 3 {
		t.Fatalf("PanwShmerRa1 expected 3, got %d", pages1)
	}

	// ZangriArzshtwnhRa (distinct values)
	distinctCats, err := za.SelectDistinctValues[testCategoryFld](za.NewQuery(conn, tmpl).S, &tmpl.Category)
	if err != nil || len(distinctCats) != 3 {
		t.Fatalf("ZangriArzshtwnhRa expected 3 distinct categories, got %v (err=%v)", distinctCats, err)
	}
}

// TestBatchAndRowStreaming tests PrBatchChargy and PrTwlwChargy pagination iterators.
func TestBatchAndRowStreaming(t *testing.T) {
	conn := setupTestItems(t)

	for i := 0; i < 5; i++ {
		it := &testItem{}
		it.Title.Value = fmt.Sprintf("stream_%d", i)
		it.Qty.Value = int64(i)
		if err := za.InsertFull(conn, it); err != nil {
			t.Fatal(err)
		}
	}

	tmpl := &testItem{}
	qBatch := za.NewQuery(conn, tmpl)
	qBatch.S.Limit = 2
	qBatch.S.OrderBy(&tmpl.Qty, za.Ascending)

	batchSizes := []int{}
	if err := za.ForEachBatch(qBatch, 2, func(items []*testItem) {
		batchSizes = append(batchSizes, len(items))
	}); err != nil {
		t.Fatalf("PrBatchChargy failed: %v", err)
	}
	if len(batchSizes) != 3 || batchSizes[0] != 2 || batchSizes[1] != 2 || batchSizes[2] != 1 {
		t.Fatalf("unexpected batch sizes: %v", batchSizes)
	}

	qRow := za.NewQuery(conn, tmpl)
	qRow.S.Limit = 2
	qRow.S.OrderBy(&tmpl.Qty, za.Ascending)
	seen := 0
	if err := za.ForEach(qRow, func(it *testItem) {
		seen++
	}); err != nil {
		t.Fatalf("PrTwlwChargy failed: %v", err)
	}
	if seen != 5 {
		t.Fatalf("PrTwlwChargy expected 5 items, got %d", seen)
	}
}

// TestSchemaMigrationAndIndexes tests TableShth, TableJwrkrh column migration, TableKalmShth, TableKalmWachwh, and IndexLri.
func TestSchemaMigrationAndIndexes(t *testing.T) {
	conn := testSQLiteConn(t)

	tbl := za.TableName(&testMigV1{})
	exists, err := za.TableExists(conn, tbl)
	if err != nil || exists {
		t.Fatalf("expected table not to exist initially, exists=%v err=%v", exists, err)
	}

	if err := conn.CreateOrUpdateTable(tbl, &testMigV1{}); err != nil {
		t.Fatalf("create testMigV1 failed: %v", err)
	}

	exists, err = za.TableExists(conn, tbl)
	if err != nil || !exists {
		t.Fatalf("expected table to exist, exists=%v err=%v", exists, err)
	}

	hasExtra, err := conn.TableHasColumn(tbl, "extra")
	if err != nil || hasExtra {
		t.Fatalf("expected extra column not to exist yet, hasExtra=%v err=%v", hasExtra, err)
	}

	// Migrate to V2 (adds Extra column)
	if err := conn.CreateOrUpdateTable(tbl, &testMigV2{}); err != nil {
		t.Fatalf("migrate testMigV2 failed: %v", err)
	}
	hasExtra, err = conn.TableHasColumn(tbl, "extra")
	if err != nil || !hasExtra {
		t.Fatalf("expected extra column after migration, hasExtra=%v err=%v", hasExtra, err)
	}

	// TableKalmWachwh directly
	if err := conn.AddTableColumn(tbl, "manual_col", "TEXT", "''"); err != nil {
		t.Fatalf("TableKalmWachwh failed: %v", err)
	}
	hasManual, err := conn.TableHasColumn(tbl, "manual_col")
	if err != nil || !hasManual {
		t.Fatalf("expected manual_col to exist, hasManual=%v err=%v", hasManual, err)
	}

	// Verify IndexLri index created for testItem (SQLite creates indexes on existing-table migration pass)
	if err := conn.CreateOrUpdateTable(za.TableName(&testItem{}), &testItem{}); err != nil {
		t.Fatal(err)
	}
	if err := conn.CreateOrUpdateTable(za.TableName(&testItem{}), &testItem{}); err != nil {
		t.Fatal(err)
	}
	var idxCount int
	if err := conn.SQLDB.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name='idx_test_item_cat'").Scan(&idxCount); err != nil {
		t.Fatal(err)
	}
	if idxCount != 1 {
		t.Fatalf("expected idx_test_item_cat index to exist, got %d", idxCount)
	}
}

// TestSqliteFTS5 tests creating an FTS5 virtual table via IsSqliteFullTextTable and querying with ChrthhMatchSqlite.
func TestSqliteFTS5(t *testing.T) {
	conn := testSQLiteConn(t)

	if err := conn.CreateOrUpdateTable(za.TableName(&testFTSItem{}), &testFTSItem{}); err != nil {
		t.Fatalf("create FTS5 table failed: %v", err)
	}

	f1 := &testFTSItem{}
	f1.Title.Value = "Pashto Accounting Guide"
	f1.Notes.Value = "Invoices and ledgers"
	if err := za.InsertTable(conn, f1, za.TableName(f1), false); err != nil {
		t.Fatalf("insert FTS5 f1 failed: %v", err)
	}

	f2 := &testFTSItem{}
	f2.Title.Value = "Inventory Report"
	f2.Notes.Value = "Warehouse stock levels"
	if err := za.InsertTable(conn, f2, za.TableName(f2), false); err != nil {
		t.Fatalf("insert FTS5 f2 failed: %v", err)
	}

	q := za.NewQuery(conn, &testFTSItem{})
	q.S.AddWhere(za.WhereMatchSQLite{Value: "Accounting"})
	res, err := za.Get(q)
	if err != nil {
		t.Fatalf("FTS5 query failed: %v", err)
	}
	if len(res) != 1 || res[0].Title.Value != "Pashto Accounting Guide" {
		t.Fatalf("unexpected FTS5 results: %+v", res)
	}
}

// TestRelationsJoinsAndPreload tests Wtrh joins, ForeignKeyItemField lazy/eager loading, and Wrstar_twki_smbal child loading.
func TestRelationsJoinsAndPreload(t *testing.T) {
	conn := setupTestItems(t)

	p1 := &testParent{}
	p1.Title.Value = "Parent One"
	if err := za.InsertFull(conn, p1); err != nil {
		t.Fatal(err)
	}
	p2 := &testParent{}
	p2.Title.Value = "Parent Two"
	if err := za.InsertFull(conn, p2); err != nil {
		t.Fatal(err)
	}

	c1 := &testItem{}
	c1.Title.Value = "Child A"
	c1.ParentID.Value = p1.GetID()
	if err := za.InsertFull(conn, c1); err != nil {
		t.Fatal(err)
	}

	c2 := &testItem{}
	c2.Title.Value = "Child B"
	c2.ParentID.Value = p1.GetID()
	if err := za.InsertFull(conn, c2); err != nil {
		t.Fatal(err)
	}

	c3 := &testItem{}
	c3.Title.Value = "Child C"
	c3.ParentID.Value = p2.GetID()
	if err := za.InsertFull(conn, c3); err != nil {
		t.Fatal(err)
	}

	// Lazy ForeignKeyItemField.TwkyRa
	loadedParent, err := c1.ParentID.GetRelatedItem(conn)
	if err != nil || loadedParent.Title.Value != "Parent One" {
		t.Fatalf("TwkyRa failed: err=%v parent=%+v", err, loadedParent)
	}

	// Eager Wrsrh on Query
	itemTmpl := &testItem{}
	qChild := za.NewQuery(conn, itemTmpl)
	qChild.S.With(&itemTmpl.ParentID)
	qChild.S.OrderBy(&itemTmpl.Title, za.Ascending)
	children, err := za.Get(qChild)
	if err != nil || len(children) != 3 {
		t.Fatalf("Wrsrh query failed: err=%v len=%d", err, len(children))
	}
	if p := children[0].ParentID.GetItem(); p == nil || p.(*testParent).Title.Value != "Parent One" {
		t.Fatalf("expected eager loaded Parent One on Child A, got %v", p)
	}

	// Batch child preloading via Wrstar_twki_smbal
	parents, err := za.Get(za.NewQuery(conn, &testParent{}))
	if err != nil || len(parents) != 2 {
		t.Fatalf("parents query failed: err=%v len=%d", err, len(parents))
	}
	za.LoadChildren(testParentChildRel{}, conn, parents, nil)
	for _, p := range parents {
		if p.GetID() == p1.GetID() && len(p.Children.ChildItems) != 2 {
			t.Fatalf("expected 2 children on p1, got %d", len(p.Children.ChildItems))
		}
		if p.GetID() == p2.GetID() && len(p.Children.ChildItems) != 1 {
			t.Fatalf("expected 1 child on p2, got %d", len(p.Children.ChildItems))
		}
	}

	// SQL INNER JOIN via Wtrh
	parentTmpl := &testParent{}
	qJoin := za.NewQuery(conn, itemTmpl)
	qParentJoin := za.NewQuery(conn, parentTmpl)
	qParentJoin.S.WhereEq(&parentTmpl.Title, "Parent One")
	za.JoinQuery(qJoin, &itemTmpl.ParentID, qParentJoin, &parentTmpl.ID, nil, nil)
	joined, err := za.Get(qJoin)
	if err != nil || len(joined) != 2 {
		t.Fatalf("Wtrh join expected 2 children for Parent One, got %d (err=%v)", len(joined), err)
	}
}

// TestHooksAndCallbacks tests DBConnection hooks and model Smwn_wshw callback.
func TestHooksAndCallbacks(t *testing.T) {
	conn := setupTestItems(t)

	it := &testItem{}
	it.Title.Value = "hooked"
	if err := za.InsertFull(conn, it); err != nil {
		t.Fatal(err)
	}

	it.Title.Value = "hooked_upd"
	if err := za.Update(it, &it.Title); err != nil {
		t.Fatal(err)
	}
	if it.UpdatedAt.Value == "" {
		t.Fatalf("expected Smwn_nith timestamp to be set on update")
	}

	if err := za.Delete(it); err != nil {
		t.Fatal(err)
	}
}

// TestMultiLangCacheColumns tests CacheFld column creation and language-specific querying.
func TestMultiLangCacheColumns(t *testing.T) {
	conn := testSQLiteConn(t)

	if err := conn.CreateOrUpdateTable(za.TableName(&testMultiLangItem{}), &testMultiLangItem{}); err != nil {
		t.Fatalf("create multilang table failed: %v", err)
	}

	for _, col := range []string{"title_en", "title_ps"} {
		ok, err := conn.TableHasColumn(za.TableName(&testMultiLangItem{}), col)
		if err != nil || !ok {
			t.Fatalf("expected cache column %s to exist, ok=%v err=%v", col, ok, err)
		}
	}

	itEn := &testMultiLangItem{}
	itEn.ID.Value = za.NewULIDString()
	itEn.Title.Value = "English Title"
	if err := za.InsertNewManyHasIDs(conn, []*testMultiLangItem{itEn}, func(m *testMultiLangItem) []za.Field {
		return []za.Field{&m.ID, &m.Title}
	}, "en", nil); err != nil {
		t.Fatalf("insert en failed: %v", err)
	}

	itPs := &testMultiLangItem{}
	itPs.ID.Value = za.NewULIDString()
	itPs.Title.Value = "Pashto Title"
	if err := za.InsertNewManyHasIDs(conn, []*testMultiLangItem{itPs}, func(m *testMultiLangItem) []za.Field {
		return []za.Field{&m.ID, &m.Title}
	}, "ps", nil); err != nil {
		t.Fatalf("insert ps failed: %v", err)
	}

	qEn := za.NewQuery(conn, &testMultiLangItem{})
	qEn.S.Lang = "en"
	gotEn, err := za.GetByID(qEn, itEn.GetID())
	if err != nil || gotEn.Title.Value != "English Title" {
		t.Fatalf("expected English Title, got %q (err=%v)", gotEn.Title.Value, err)
	}

	qPs := za.NewQuery(conn, &testMultiLangItem{})
	qPs.S.Lang = "ps"
	gotPs, err := za.GetByID(qPs, itPs.GetID())
	if err != nil || gotPs.Title.Value != "Pashto Title" {
		t.Fatalf("expected Pashto Title, got %q (err=%v)", gotPs.Title.Value, err)
	}
}

// TestFieldTypesAndJSON tests round-tripping diverse field types, JSON marshaling/unmarshaling, and raw SQL execution.
func TestFieldTypesAndJSON(t *testing.T) {
	conn := setupTestItems(t)

	day := time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC)
	when := time.Date(2026, 5, 10, 14, 30, 15, 0, time.UTC)

	it := &testItem{}
	it.Title.Value = "types_test"
	it.Qty.Value = 99
	it.Flag.Value = 1
	it.Day.SetStringValue("2026-05-10")
	it.WhenDt.SetStringValue("2026-05-10T14:30:15Z")
	it.Notes.Value = "multiline\nnotes"
	if err := za.InsertFull(conn, it); err != nil {
		t.Fatal(err)
	}

	got, err := za.GetByID(za.NewQuery(conn, &testItem{}), it.GetID())
	if err != nil {
		t.Fatal(err)
	}
	if got.Qty.Value != 99 || got.Flag.Value != 1 || got.Notes.Value != "multiline\nnotes" {
		t.Fatalf("field round-trip mismatch: %+v", got)
	}
	if !got.Day.GetTime().Equal(day) {
		t.Fatalf("DateField mismatch: got %v want %v", got.Day.GetTime(), day)
	}
	if !got.WhenDt.GetTime().Equal(when) {
		t.Fatalf("DatetimeField mismatch: got %v want %v", got.WhenDt.GetTime(), when)
	}

	// JSON marshal/unmarshal of zmafld[T]
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	var decoded testItem
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if decoded.Title.Value != "types_test" || decoded.Qty.Value != 99 {
		t.Fatalf("JSON round-trip mismatch: %+v", decoded)
	}

	// Raw SQL execution via KweriWchlwh
	if err := conn.ExecSQL("UPDATE test_item SET qty = 123 WHERE title = 'types_test'"); err != nil {
		t.Fatalf("KweriWchlwh failed: %v", err)
	}
	gotAfterRaw, err := za.GetByID(za.NewQuery(conn, &testItem{}), it.GetID())
	if err != nil || gotAfterRaw.Qty.Value != 123 {
		t.Fatalf("expected qty=123 after KweriWchlwh, got %d (err=%v)", gotAfterRaw.Qty.Value, err)
	}
}
