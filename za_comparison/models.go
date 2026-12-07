package za_comparison

import (
	"context"
	"database/sql"
	"fmt"
	"za"
	"za/za_comparison/ent"
	"path/filepath"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	_ "modernc.org/sqlite"
)

// --- za model ---

type benchNameFld struct{ za.TextFieldVarchar100 }

func (benchNameFld) FieldName() string { return "name" }

type benchCategoryFld struct{ za.TextFieldVarchar100 }

func (benchCategoryFld) FieldName() string { return "category" }

type benchQtyFld struct{ za.IntegerField }

func (benchQtyFld) FieldName() string { return "qty" }

type benchNotesFld struct{ za.TextField }

func (benchNotesFld) FieldName() string { return "notes" }

// BenchItem is the za ORM model used for benchmarks.
type BenchItem struct {
	za.DBItem
	za.Model[*BenchItem]

	Name     benchNameFld
	Category benchCategoryFld
	Qty      benchQtyFld
	Notes    benchNotesFld
}

func (d *BenchItem) CustomTableName() string {
	return "bench_item"
}

func (d *BenchItem) TableJoin() []za.TableJoinI {
	return nil
}

func (d *BenchItem) GetName(twky za.DBItemI, zbh string) string {
	return d.Name.Value
}

func (d *BenchItem) NewInstance() *BenchItem {
	return &BenchItem{}
}

func (d *BenchItem) SelectFields() []za.Field {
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

func (d *BenchItem) AchwlBrkhe() []za.Field {
	return d.SelectFields()
}

// --- GORM model ---

// GormItem is the GORM model matching BenchItem and ent.Item.
type GormItem struct {
	ID       string `gorm:"column:id;primaryKey;type:text"`
	SisNith  string `gorm:"column:sis_nith;type:text"`
	SmwnNith string `gorm:"column:smwn_nith;type:text"`
	Name     string `gorm:"column:name;type:varchar(100)"`
	Category string `gorm:"column:category;type:varchar(100)"`
	Qty      int64  `gorm:"column:qty"`
	Notes    string `gorm:"column:notes;type:text"`
}

func (GormItem) TableName() string {
	return "gorm_items"
}

// --- Shared SQLite setup helpers ---

func openSharedSQLite(tb testing.TB, name string) *sql.DB {
	tb.Helper()

	dbPath := filepath.Join(tb.TempDir(), name+".db")
	db, err := sql.Open("sqlite", dbPath+"?_texttotime=false")
	if err != nil {
		tb.Fatal(err)
	}
	if _, err := db.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		_ = db.Close()
		tb.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(0)

	tb.Cleanup(func() {
		_ = db.Close()
	})
	return db
}

func setupZA(tb testing.TB) *za.DBConnection {
	tb.Helper()

	mcon := za.NewDBConnection(&za.DBConnection{
		DBName:     "bench_za",
		IsSQLite: true,
	})
	mcon.ConnectSQLitePath(tb.TempDir())
	tb.Cleanup(func() {
		mcon.Close()
	})

	if err := mcon.CreateOrUpdateTable(za.TableName(&BenchItem{}), &BenchItem{}); err != nil {
		tb.Fatal(err)
	}
	return mcon
}

func seedZA(tb testing.TB, mcon *za.DBConnection, count int) (targetID string, targetItem *BenchItem) {
	tb.Helper()

	tx, err := mcon.SQLDB.Begin()
	if err != nil {
		tb.Fatal(err)
	}
	for i := 0; i < count; i++ {
		item := &BenchItem{}
		item.Name.Value = fmt.Sprintf("item_%04d", i)
		item.Category.Value = fmt.Sprintf("cat_%d", i%10)
		item.Qty.Value = int64(i * 3)
		item.Notes.Value = "benchmark row payload"

		if err := za.InsertFullTx(mcon, item, tx); err != nil {
			_ = tx.Rollback()
			tb.Fatal(err)
		}
		if i == count/2 {
			targetID = item.GetID()
			targetItem = item
		}
	}
	if err := tx.Commit(); err != nil {
		tb.Fatal(err)
	}
	if targetItem != nil {
		targetItem.Conn = mcon
		targetItem.Table = za.TableName(targetItem)
	}
	return targetID, targetItem
}

func setupGORM(tb testing.TB) *gorm.DB {
	tb.Helper()

	sqlDB := openSharedSQLite(tb, "bench_gorm")
	db, err := gorm.Open(sqlite.New(sqlite.Config{
		DriverName: "sqlite",
		Conn:       sqlDB,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		tb.Fatal(err)
	}
	if err := db.AutoMigrate(&GormItem{}); err != nil {
		tb.Fatal(err)
	}
	return db
}

func seedGORM(tb testing.TB, db *gorm.DB, count int) string {
	tb.Helper()

	items := make([]GormItem, count)
	for i := 0; i < count; i++ {
		items[i] = GormItem{
			ID:       za.NewULIDString(),
			Name:     fmt.Sprintf("item_%04d", i),
			Category: fmt.Sprintf("cat_%d", i%10),
			Qty:      int64(i * 3),
			Notes:    "benchmark row payload",
		}
	}
	if err := db.CreateInBatches(&items, 100).Error; err != nil {
		tb.Fatal(err)
	}
	return items[count/2].ID
}

func setupENT(tb testing.TB) *ent.Client {
	tb.Helper()

	sqlDB := openSharedSQLite(tb, "bench_ent")
	if _, err := sqlDB.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		tb.Fatal(err)
	}
	drv := entsql.OpenDB(dialect.SQLite, sqlDB)
	client := ent.NewClient(ent.Driver(drv))
	tb.Cleanup(func() {
		_ = client.Close()
	})

	if err := client.Schema.Create(context.Background()); err != nil {
		tb.Fatal(err)
	}
	return client
}

func seedENT(tb testing.TB, client *ent.Client, count int) string {
	tb.Helper()

	ctx := context.Background()
	tx, err := client.Tx(ctx)
	if err != nil {
		tb.Fatal(err)
	}

	var targetID string
	for i := 0; i < count; i++ {
		id := za.NewULIDString()
		if err := tx.Item.Create().
			SetID(id).
			SetName(fmt.Sprintf("item_%04d", i)).
			SetCategory(fmt.Sprintf("cat_%d", i%10)).
			SetQty(int64(i * 3)).
			SetNotes("benchmark row payload").
			Exec(ctx); err != nil {
			_ = tx.Rollback()
			tb.Fatal(err)
		}
		if i == count/2 {
			targetID = id
		}
	}
	if err := tx.Commit(); err != nil {
		tb.Fatal(err)
	}
	return targetID
}
