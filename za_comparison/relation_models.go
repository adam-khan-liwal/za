package za_comparison

import (
	"context"
	"fmt"
	"za"
	"za/za_comparison/ent"
	"testing"

	"gorm.io/gorm"
)

// --- za relation models ---

type benchParentFKFld struct {
	za.ForeignKeyItemField[*BenchParent]
}

func (benchParentFKFld) FieldName() string { return "parent_id" }

// BenchParent is the parent za ORM model for preload and sub-item benchmarks.
type BenchParent struct {
	za.DBItem
	za.Model[*BenchParent]

	Name     benchNameFld
	Category benchCategoryFld
	Children za.TableJoinSimple[BenchChild, *BenchChild]
}

func (d *BenchParent) CustomTableName() string               { return "bench_parent" }
func (d *BenchParent) TableJoin() []za.TableJoinI            { return nil }
func (d *BenchParent) GetName(_ za.DBItemI, _ string) string { return d.Name.Value }
func (d *BenchParent) NewInstance() *BenchParent             { return &BenchParent{} }
func (d *BenchParent) SelectFields() []za.Field {
	return []za.Field{
		&d.ID,
		&d.CreatedAt,
		&d.UpdatedAt,
		&d.Name,
		&d.Category,
	}
}

// BenchChild is the child za ORM model referencing BenchParent via ParentID.
type BenchChild struct {
	za.DBItem
	za.Model[*BenchChild]

	Name     benchNameFld
	Qty      benchQtyFld
	Notes    benchNotesFld
	ParentID benchParentFKFld
}

func (d *BenchChild) CustomTableName() string               { return "bench_child" }
func (d *BenchChild) TableJoin() []za.TableJoinI            { return nil }
func (d *BenchChild) GetName(_ za.DBItemI, _ string) string { return d.Name.Value }
func (d *BenchChild) NewInstance() *BenchChild              { return &BenchChild{} }
func (d *BenchChild) SelectFields() []za.Field {
	return []za.Field{
		&d.ID,
		&d.CreatedAt,
		&d.UpdatedAt,
		&d.Name,
		&d.Qty,
		&d.Notes,
		&d.ParentID,
	}
}

// --- GORM relation models ---

// GormParent is the parent GORM model matching BenchParent and ent.Parent.
type GormParent struct {
	ID       string      `gorm:"column:id;primaryKey;type:text"`
	SisNith  string      `gorm:"column:sis_nith;type:text"`
	SmwnNith string      `gorm:"column:smwn_nith;type:text"`
	Name     string      `gorm:"column:name;type:varchar(100)"`
	Category string      `gorm:"column:category;type:varchar(100)"`
	Children []GormChild `gorm:"foreignKey:ParentID;references:ID"`
}

func (GormParent) TableName() string { return "gorm_parents" }

// GormChild is the child GORM model matching BenchChild and ent.Child.
type GormChild struct {
	ID       string      `gorm:"column:id;primaryKey;type:text"`
	SisNith  string      `gorm:"column:sis_nith;type:text"`
	SmwnNith string      `gorm:"column:smwn_nith;type:text"`
	Name     string      `gorm:"column:name;type:varchar(100)"`
	Qty      int64       `gorm:"column:qty"`
	Notes    string      `gorm:"column:notes;type:text"`
	ParentID string      `gorm:"column:parent_id;type:text"`
	Parent   *GormParent `gorm:"foreignKey:ParentID;references:ID"`
}

func (GormChild) TableName() string { return "gorm_children" }

// --- Setup & seed helpers ---

func setupRelationZA(tb testing.TB) *za.DBConnection {
	tb.Helper()

	mcon := za.NewDBConnection(&za.DBConnection{
		DBName:   "bench_rel_za",
		IsSQLite: true,
	})
	mcon.ConnectSQLitePath(tb.TempDir())
	tb.Cleanup(func() {
		mcon.Close()
	})

	if err := mcon.CreateOrUpdateTable(za.TableName(&BenchParent{}), &BenchParent{}); err != nil {
		tb.Fatal(err)
	}
	if err := mcon.CreateOrUpdateTable(za.TableName(&BenchChild{}), &BenchChild{}); err != nil {
		tb.Fatal(err)
	}
	return mcon
}

func seedRelationZA(tb testing.TB, mcon *za.DBConnection, parentCount, childrenPerParent int) {
	tb.Helper()

	tx, err := mcon.SQLDB.Begin()
	if err != nil {
		tb.Fatal(err)
	}

	for p := 0; p < parentCount; p++ {
		parent := &BenchParent{}
		parent.Name.Value = fmt.Sprintf("parent_%04d", p)
		parent.Category.Value = fmt.Sprintf("cat_%d", p%10)
		if err := za.InsertFullTx(mcon, parent, tx); err != nil {
			_ = tx.Rollback()
			tb.Fatal(err)
		}
		for c := 0; c < childrenPerParent; c++ {
			child := &BenchChild{}
			child.Name.Value = fmt.Sprintf("child_%04d_%02d", p, c)
			child.Qty.Value = int64(p*childrenPerParent + c)
			child.Notes.Value = "benchmark child payload"
			child.ParentID.Value = parent.GetID()
			if err := za.InsertFullTx(mcon, child, tx); err != nil {
				_ = tx.Rollback()
				tb.Fatal(err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		tb.Fatal(err)
	}
}

func setupRelationGORM(tb testing.TB) *gorm.DB {
	tb.Helper()

	db := setupGORM(tb)
	if err := db.AutoMigrate(&GormParent{}, &GormChild{}); err != nil {
		tb.Fatal(err)
	}
	return db
}

func seedRelationGORM(tb testing.TB, db *gorm.DB, parentCount, childrenPerParent int) {
	tb.Helper()

	parents := make([]GormParent, parentCount)
	children := make([]GormChild, 0, parentCount*childrenPerParent)
	for p := 0; p < parentCount; p++ {
		pid := za.NewULIDString()
		parents[p] = GormParent{
			ID:       pid,
			Name:     fmt.Sprintf("parent_%04d", p),
			Category: fmt.Sprintf("cat_%d", p%10),
		}
		for c := 0; c < childrenPerParent; c++ {
			children = append(children, GormChild{
				ID:       za.NewULIDString(),
				Name:     fmt.Sprintf("child_%04d_%02d", p, c),
				Qty:      int64(p*childrenPerParent + c),
				Notes:    "benchmark child payload",
				ParentID: pid,
			})
		}
	}
	if err := db.CreateInBatches(&parents, 100).Error; err != nil {
		tb.Fatal(err)
	}
	if err := db.CreateInBatches(&children, 100).Error; err != nil {
		tb.Fatal(err)
	}
}

func seedRelationENT(tb testing.TB, client *ent.Client, parentCount, childrenPerParent int) {
	tb.Helper()

	ctx := context.Background()
	tx, err := client.Tx(ctx)
	if err != nil {
		tb.Fatal(err)
	}

	for p := 0; p < parentCount; p++ {
		pid := za.NewULIDString()
		if err := tx.Parent.Create().
			SetID(pid).
			SetName(fmt.Sprintf("parent_%04d", p)).
			SetCategory(fmt.Sprintf("cat_%d", p%10)).
			Exec(ctx); err != nil {
			_ = tx.Rollback()
			tb.Fatal(err)
		}
		for c := 0; c < childrenPerParent; c++ {
			if err := tx.Child.Create().
				SetID(za.NewULIDString()).
				SetName(fmt.Sprintf("child_%04d_%02d", p, c)).
				SetQty(int64(p*childrenPerParent + c)).
				SetNotes("benchmark child payload").
				SetParentID(pid).
				Exec(ctx); err != nil {
				_ = tx.Rollback()
				tb.Fatal(err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		tb.Fatal(err)
	}
}
