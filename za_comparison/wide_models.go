package za_comparison

import (
	"context"
	"fmt"
	"za"
	"za/za_comparison/ent"
	"testing"

	"gorm.io/gorm"
)

// --- za 50-field model ---

type wideF01Fld struct{ za.TextFieldVarchar100 }
type wideF02Fld struct{ za.TextFieldVarchar100 }
type wideF03Fld struct{ za.TextFieldVarchar100 }
type wideF04Fld struct{ za.TextFieldVarchar100 }
type wideF05Fld struct{ za.TextFieldVarchar100 }
type wideF06Fld struct{ za.TextFieldVarchar100 }
type wideF07Fld struct{ za.TextFieldVarchar100 }
type wideF08Fld struct{ za.TextFieldVarchar100 }
type wideF09Fld struct{ za.TextFieldVarchar100 }
type wideF10Fld struct{ za.TextFieldVarchar100 }
type wideF11Fld struct{ za.TextFieldVarchar100 }
type wideF12Fld struct{ za.TextFieldVarchar100 }
type wideF13Fld struct{ za.TextFieldVarchar100 }
type wideF14Fld struct{ za.TextFieldVarchar100 }
type wideF15Fld struct{ za.TextFieldVarchar100 }
type wideF16Fld struct{ za.TextFieldVarchar100 }
type wideF17Fld struct{ za.TextFieldVarchar100 }
type wideF18Fld struct{ za.TextFieldVarchar100 }
type wideF19Fld struct{ za.TextFieldVarchar100 }
type wideF20Fld struct{ za.TextFieldVarchar100 }
type wideF21Fld struct{ za.TextFieldVarchar100 }
type wideF22Fld struct{ za.TextFieldVarchar100 }

type wideF23Fld struct{ za.IntegerField }
type wideF24Fld struct{ za.IntegerField }
type wideF25Fld struct{ za.IntegerField }
type wideF26Fld struct{ za.IntegerField }
type wideF27Fld struct{ za.IntegerField }
type wideF28Fld struct{ za.IntegerField }
type wideF29Fld struct{ za.IntegerField }
type wideF30Fld struct{ za.IntegerField }
type wideF31Fld struct{ za.IntegerField }
type wideF32Fld struct{ za.IntegerField }
type wideF33Fld struct{ za.IntegerField }
type wideF34Fld struct{ za.IntegerField }
type wideF35Fld struct{ za.IntegerField }
type wideF36Fld struct{ za.IntegerField }
type wideF37Fld struct{ za.IntegerField }
type wideF38Fld struct{ za.IntegerField }
type wideF39Fld struct{ za.IntegerField }
type wideF40Fld struct{ za.IntegerField }
type wideF41Fld struct{ za.IntegerField }
type wideF42Fld struct{ za.IntegerField }
type wideF43Fld struct{ za.IntegerField }

func (wideF01Fld) FieldName() string { return "f01" }
func (wideF02Fld) FieldName() string { return "f02" }
func (wideF03Fld) FieldName() string { return "f03" }
func (wideF04Fld) FieldName() string { return "f04" }
func (wideF05Fld) FieldName() string { return "f05" }
func (wideF06Fld) FieldName() string { return "f06" }
func (wideF07Fld) FieldName() string { return "f07" }
func (wideF08Fld) FieldName() string { return "f08" }
func (wideF09Fld) FieldName() string { return "f09" }
func (wideF10Fld) FieldName() string { return "f10" }
func (wideF11Fld) FieldName() string { return "f11" }
func (wideF12Fld) FieldName() string { return "f12" }
func (wideF13Fld) FieldName() string { return "f13" }
func (wideF14Fld) FieldName() string { return "f14" }
func (wideF15Fld) FieldName() string { return "f15" }
func (wideF16Fld) FieldName() string { return "f16" }
func (wideF17Fld) FieldName() string { return "f17" }
func (wideF18Fld) FieldName() string { return "f18" }
func (wideF19Fld) FieldName() string { return "f19" }
func (wideF20Fld) FieldName() string { return "f20" }
func (wideF21Fld) FieldName() string { return "f21" }
func (wideF22Fld) FieldName() string { return "f22" }
func (wideF23Fld) FieldName() string { return "f23" }
func (wideF24Fld) FieldName() string { return "f24" }
func (wideF25Fld) FieldName() string { return "f25" }
func (wideF26Fld) FieldName() string { return "f26" }
func (wideF27Fld) FieldName() string { return "f27" }
func (wideF28Fld) FieldName() string { return "f28" }
func (wideF29Fld) FieldName() string { return "f29" }
func (wideF30Fld) FieldName() string { return "f30" }
func (wideF31Fld) FieldName() string { return "f31" }
func (wideF32Fld) FieldName() string { return "f32" }
func (wideF33Fld) FieldName() string { return "f33" }
func (wideF34Fld) FieldName() string { return "f34" }
func (wideF35Fld) FieldName() string { return "f35" }
func (wideF36Fld) FieldName() string { return "f36" }
func (wideF37Fld) FieldName() string { return "f37" }
func (wideF38Fld) FieldName() string { return "f38" }
func (wideF39Fld) FieldName() string { return "f39" }
func (wideF40Fld) FieldName() string { return "f40" }
func (wideF41Fld) FieldName() string { return "f41" }
func (wideF42Fld) FieldName() string { return "f42" }
func (wideF43Fld) FieldName() string { return "f43" }

// WideBenchItem is a 50-field za ORM model used for wide-struct benchmarks.
type WideBenchItem struct {
	za.DBItem
	za.Model[*WideBenchItem]

	Name     benchNameFld
	Category benchCategoryFld
	Qty      benchQtyFld
	Notes    benchNotesFld

	F01 wideF01Fld
	F02 wideF02Fld
	F03 wideF03Fld
	F04 wideF04Fld
	F05 wideF05Fld
	F06 wideF06Fld
	F07 wideF07Fld
	F08 wideF08Fld
	F09 wideF09Fld
	F10 wideF10Fld
	F11 wideF11Fld
	F12 wideF12Fld
	F13 wideF13Fld
	F14 wideF14Fld
	F15 wideF15Fld
	F16 wideF16Fld
	F17 wideF17Fld
	F18 wideF18Fld
	F19 wideF19Fld
	F20 wideF20Fld
	F21 wideF21Fld
	F22 wideF22Fld
	F23 wideF23Fld
	F24 wideF24Fld
	F25 wideF25Fld
	F26 wideF26Fld
	F27 wideF27Fld
	F28 wideF28Fld
	F29 wideF29Fld
	F30 wideF30Fld
	F31 wideF31Fld
	F32 wideF32Fld
	F33 wideF33Fld
	F34 wideF34Fld
	F35 wideF35Fld
	F36 wideF36Fld
	F37 wideF37Fld
	F38 wideF38Fld
	F39 wideF39Fld
	F40 wideF40Fld
	F41 wideF41Fld
	F42 wideF42Fld
	F43 wideF43Fld
}

func (d *WideBenchItem) CustomTableName() string            { return "wide_bench_item" }
func (d *WideBenchItem) TableJoin() []za.TableJoinI     { return nil }
func (d *WideBenchItem) GetName(_ za.DBItemI, _ string) string { return d.Name.Value }
func (d *WideBenchItem) NewInstance() *WideBenchItem  { return &WideBenchItem{} }

func (d *WideBenchItem) SelectFields() []za.Field {
	return []za.Field{
		&d.ID, &d.CreatedAt, &d.UpdatedAt,
		&d.Name, &d.Category, &d.Qty, &d.Notes,
		&d.F01, &d.F02, &d.F03, &d.F04, &d.F05, &d.F06, &d.F07, &d.F08, &d.F09, &d.F10,
		&d.F11, &d.F12, &d.F13, &d.F14, &d.F15, &d.F16, &d.F17, &d.F18, &d.F19, &d.F20,
		&d.F21, &d.F22, &d.F23, &d.F24, &d.F25, &d.F26, &d.F27, &d.F28, &d.F29, &d.F30,
		&d.F31, &d.F32, &d.F33, &d.F34, &d.F35, &d.F36, &d.F37, &d.F38, &d.F39, &d.F40,
		&d.F41, &d.F42, &d.F43,
	}
}

func (d *WideBenchItem) AchwlBrkhe() []za.Field {
	return d.SelectFields()
}

func (d *WideBenchItem) payloadFields() []za.Field {
	return []za.Field{
		&d.Name, &d.Category, &d.Qty, &d.Notes,
		&d.F01, &d.F02, &d.F03, &d.F04, &d.F05, &d.F06, &d.F07, &d.F08, &d.F09, &d.F10,
		&d.F11, &d.F12, &d.F13, &d.F14, &d.F15, &d.F16, &d.F17, &d.F18, &d.F19, &d.F20,
		&d.F21, &d.F22, &d.F23, &d.F24, &d.F25, &d.F26, &d.F27, &d.F28, &d.F29, &d.F30,
		&d.F31, &d.F32, &d.F33, &d.F34, &d.F35, &d.F36, &d.F37, &d.F38, &d.F39, &d.F40,
		&d.F41, &d.F42, &d.F43,
	}
}

// --- GORM 50-field model ---

// WideGormItem is a 50-field GORM model matching WideBenchItem and ent.WideItem.
type WideGormItem struct {
	ID       string `gorm:"column:id;primaryKey;type:text"`
	SisNith  string `gorm:"column:sis_nith;type:text"`
	SmwnNith string `gorm:"column:smwn_nith;type:text"`
	Name     string `gorm:"column:name;type:varchar(100)"`
	Category string `gorm:"column:category;type:varchar(100)"`
	Qty      int64  `gorm:"column:qty"`
	Notes    string `gorm:"column:notes;type:text"`

	F01 string `gorm:"column:f01;type:varchar(100)"`
	F02 string `gorm:"column:f02;type:varchar(100)"`
	F03 string `gorm:"column:f03;type:varchar(100)"`
	F04 string `gorm:"column:f04;type:varchar(100)"`
	F05 string `gorm:"column:f05;type:varchar(100)"`
	F06 string `gorm:"column:f06;type:varchar(100)"`
	F07 string `gorm:"column:f07;type:varchar(100)"`
	F08 string `gorm:"column:f08;type:varchar(100)"`
	F09 string `gorm:"column:f09;type:varchar(100)"`
	F10 string `gorm:"column:f10;type:varchar(100)"`
	F11 string `gorm:"column:f11;type:varchar(100)"`
	F12 string `gorm:"column:f12;type:varchar(100)"`
	F13 string `gorm:"column:f13;type:varchar(100)"`
	F14 string `gorm:"column:f14;type:varchar(100)"`
	F15 string `gorm:"column:f15;type:varchar(100)"`
	F16 string `gorm:"column:f16;type:varchar(100)"`
	F17 string `gorm:"column:f17;type:varchar(100)"`
	F18 string `gorm:"column:f18;type:varchar(100)"`
	F19 string `gorm:"column:f19;type:varchar(100)"`
	F20 string `gorm:"column:f20;type:varchar(100)"`
	F21 string `gorm:"column:f21;type:varchar(100)"`
	F22 string `gorm:"column:f22;type:varchar(100)"`
	F23 int64  `gorm:"column:f23"`
	F24 int64  `gorm:"column:f24"`
	F25 int64  `gorm:"column:f25"`
	F26 int64  `gorm:"column:f26"`
	F27 int64  `gorm:"column:f27"`
	F28 int64  `gorm:"column:f28"`
	F29 int64  `gorm:"column:f29"`
	F30 int64  `gorm:"column:f30"`
	F31 int64  `gorm:"column:f31"`
	F32 int64  `gorm:"column:f32"`
	F33 int64  `gorm:"column:f33"`
	F34 int64  `gorm:"column:f34"`
	F35 int64  `gorm:"column:f35"`
	F36 int64  `gorm:"column:f36"`
	F37 int64  `gorm:"column:f37"`
	F38 int64  `gorm:"column:f38"`
	F39 int64  `gorm:"column:f39"`
	F40 int64  `gorm:"column:f40"`
	F41 int64  `gorm:"column:f41"`
	F42 int64  `gorm:"column:f42"`
	F43 int64  `gorm:"column:f43"`
}

func (WideGormItem) TableName() string {
	return "wide_gorm_items"
}

// --- Population & seeding helpers ---

func populateWideZA(rec *WideBenchItem, i int) {
	rec.Name.Value = fmt.Sprintf("item_%04d", i)
	rec.Category.Value = fmt.Sprintf("cat_%d", i%10)
	rec.Qty.Value = int64(i * 3)
	rec.Notes.Value = "benchmark row payload"
	rec.F01.Value = "v01"
	rec.F02.Value = "v02"
	rec.F03.Value = "v03"
	rec.F04.Value = "v04"
	rec.F05.Value = "v05"
	rec.F23.Value = int64(i)
	rec.F43.Value = int64(i + 43)
}

func populateWideGORM(rec *WideGormItem, i int) {
	rec.ID = za.NewULIDString()
	rec.Name = fmt.Sprintf("item_%04d", i)
	rec.Category = fmt.Sprintf("cat_%d", i%10)
	rec.Qty = int64(i * 3)
	rec.Notes = "benchmark row payload"
	rec.F01 = "v01"
	rec.F02 = "v02"
	rec.F03 = "v03"
	rec.F04 = "v04"
	rec.F05 = "v05"
	rec.F23 = int64(i)
	rec.F43 = int64(i + 43)
}

func setupWideZA(tb testing.TB) *za.DBConnection {
	tb.Helper()

	mcon := za.NewDBConnection(&za.DBConnection{
		DBName:     "bench_wide_za",
		IsSQLite: true,
	})
	mcon.ConnectSQLitePath(tb.TempDir())
	tb.Cleanup(func() {
		mcon.Close()
	})
	if err := mcon.CreateOrUpdateTable(za.TableName(&WideBenchItem{}), &WideBenchItem{}); err != nil {
		tb.Fatal(err)
	}
	return mcon
}

func seedWideZA(tb testing.TB, mcon *za.DBConnection, count int) (string, *WideBenchItem) {
	tb.Helper()

	tx, err := mcon.SQLDB.Begin()
	if err != nil {
		tb.Fatal(err)
	}
	var targetID string
	var targetItem *WideBenchItem
	for i := 0; i < count; i++ {
		item := &WideBenchItem{}
		populateWideZA(item, i)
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

func setupWideGORM(tb testing.TB) *gorm.DB {
	tb.Helper()
	db := setupGORM(tb)
	if err := db.AutoMigrate(&WideGormItem{}); err != nil {
		tb.Fatal(err)
	}
	return db
}

func seedWideGORM(tb testing.TB, db *gorm.DB, count int) string {
	tb.Helper()
	items := make([]WideGormItem, count)
	for i := 0; i < count; i++ {
		populateWideGORM(&items[i], i)
	}
	if err := db.CreateInBatches(&items, 100).Error; err != nil {
		tb.Fatal(err)
	}
	return items[count/2].ID
}

func seedWideENT(tb testing.TB, client *ent.Client, count int) string {
	tb.Helper()
	ctx := context.Background()
	tx, err := client.Tx(ctx)
	if err != nil {
		tb.Fatal(err)
	}
	var targetID string
	for i := 0; i < count; i++ {
		id := za.NewULIDString()
		if err := tx.WideItem.Create().
			SetID(id).
			SetName(fmt.Sprintf("item_%04d", i)).
			SetCategory(fmt.Sprintf("cat_%d", i%10)).
			SetQty(int64(i * 3)).
			SetNotes("benchmark row payload").
			SetF01("v01").
			SetF02("v02").
			SetF03("v03").
			SetF04("v04").
			SetF05("v05").
			SetF23(int64(i)).
			SetF43(int64(i + 43)).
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
