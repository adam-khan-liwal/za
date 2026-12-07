package za_comparison

import (
	"context"
	"database/sql"
	"fmt"
	"za"
	"za/za_comparison/ent"
	"za/za_comparison/ent/wideitem"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

const wideSelectCols = "gana, sis_nith, smwn_nith, name, category, qty, notes, " +
	"f01, f02, f03, f04, f05, f06, f07, f08, f09, f10, " +
	"f11, f12, f13, f14, f15, f16, f17, f18, f19, f20, " +
	"f21, f22, f23, f24, f25, f26, f27, f28, f29, f30, " +
	"f31, f32, f33, f34, f35, f36, f37, f38, f39, f40, " +
	"f41, f42, f43"

type rawWideBenchRow struct {
	IDField     string
	SisNith  string
	SmwnNith string
	Name     string
	Category string
	Qty      int64
	Notes    string
	Strs     [22]string
	Ints     [21]int64
}

func (r *rawWideBenchRow) scanPtrs() []any {
	ptrs := make([]any, 0, 50)
	ptrs = append(ptrs, &r.IDField, &r.SisNith, &r.SmwnNith, &r.Name, &r.Category, &r.Qty, &r.Notes)
	for i := range r.Strs {
		ptrs = append(ptrs, &r.Strs[i])
	}
	for i := range r.Ints {
		ptrs = append(ptrs, &r.Ints[i])
	}
	return ptrs
}

func scanRawWideRows(rows *sql.Rows, capHint int) ([]rawWideBenchRow, error) {
	defer rows.Close()
	items := make([]rawWideBenchRow, 0, capHint)
	for rows.Next() {
		var r rawWideBenchRow
		if err := rows.Scan(r.scanPtrs()...); err != nil {
			return nil, err
		}
		items = append(items, r)
	}
	return items, rows.Err()
}

func TestWideComparisonSanity(t *testing.T) {
	t.Run("za", func(t *testing.T) {
		mcon := setupWideZA(t)
		targetID, targetItem := seedWideZA(t, mcon, 20)

		tmplt := &WideBenchItem{}
		takl := za.NewQuery(mcon, tmplt)
		takl.S.WhereEq(&tmplt.ID, targetID)
		got, err := za.First(takl)
		if err != nil {
			t.Fatalf("za wide select by pk: %v", err)
		}
		if got.GetID() != targetID {
			t.Fatalf("expected id %s, got %s", targetID, got.GetID())
		}

		targetItem.Qty.Value = 999
		if err := za.Update(targetItem, &targetItem.Qty); err != nil {
			t.Fatalf("za wide update: %v", err)
		}
	})

	t.Run("gorm", func(t *testing.T) {
		db := setupWideGORM(t)
		targetID := seedWideGORM(t, db, 20)

		var got WideGormItem
		if err := db.First(&got, "id = ?", targetID).Error; err != nil {
			t.Fatalf("gorm wide select by pk: %v", err)
		}
		if got.ID != targetID {
			t.Fatalf("expected id %s, got %s", targetID, got.ID)
		}

		if err := db.Model(&WideGormItem{}).Where("id = ?", targetID).Update("qty", 999).Error; err != nil {
			t.Fatalf("gorm wide update: %v", err)
		}
	})

	t.Run("ent", func(t *testing.T) {
		client := setupENT(t)
		targetID := seedWideENT(t, client, 20)
		ctx := context.Background()

		got, err := client.WideItem.Get(ctx, targetID)
		if err != nil {
			t.Fatalf("ent wide select by pk: %v", err)
		}
		if got.ID != targetID {
			t.Fatalf("expected id %s, got %s", targetID, got.ID)
		}

		if err := client.WideItem.UpdateOneID(targetID).SetQty(999).Exec(ctx); err != nil {
			t.Fatalf("ent wide update: %v", err)
		}
	})

	t.Run("laravel", func(t *testing.T) {
		ctx := setupWideLaravel(t)
		targetID := seedWideLaravel(t, ctx, 20)

		got, err := model.Find[LaravelWideItem](ctx, targetID)
		if err != nil {
			t.Fatalf("laravel wide select by pk: %v", err)
		}
		if got.ID != targetID {
			t.Fatalf("expected id %s, got %s", targetID, got.ID)
		}

		if err := model.Update(ctx, &got, db.Values{"qty": int64(999)}); err != nil {
			t.Fatalf("laravel wide update: %v", err)
		}
	})
}

func BenchmarkWide50_Insert(b *testing.B) {
	b.Run("za", func(b *testing.B) {
		mcon := setupWideZA(b)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rec := WideBenchItem{}
			populateWideZA(&rec, i)
			if err := za.InsertFull(mcon, &rec); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("gorm", func(b *testing.B) {
		db := setupWideGORM(b)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rec := WideGormItem{}
			populateWideGORM(&rec, i)
			if err := db.Create(&rec).Error; err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("ent", func(b *testing.B) {
		client := setupENT(b)
		ctx := context.Background()
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := client.WideItem.Create().
				SetID(za.NewULIDString()).
				SetName("bench_item").
				SetCategory("cat_1").
				SetQty(int64(i)).
				SetNotes("benchmark row payload").
				SetF01("v01").
				SetF02("v02").
				SetF03("v03").
				SetF04("v04").
				SetF05("v05").
				SetF23(int64(i)).
				SetF43(int64(i + 43)).
				Exec(ctx); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("laravel", func(b *testing.B) {
		ctx := setupWideLaravel(b)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rec := makeLaravelWideItem(i)
			if err := model.Create(ctx, &rec); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("raw_sql", func(b *testing.B) {
		mcon := setupWideZA(b)
		db := mcon.SQLDB
		const q = "INSERT INTO wide_bench_item (" + wideSelectCols + ") VALUES (" +
			"?, '', '', ?, ?, ?, ?, " +
			"?, ?, ?, ?, ?, '', '', '', '', '', " +
			"'', '', '', '', '', '', '', '', '', '', " +
			"'', '', ?, 0, 0, 0, 0, 0, 0, 0, " +
			"0, 0, 0, 0, 0, 0, 0, 0, 0, 0, " +
			"0, 0, ?)"
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := db.Exec(q, za.NewULIDString(), "bench_item", "cat_1", int64(i), "benchmark row payload",
				"v01", "v02", "v03", "v04", "v05", int64(i), int64(i+43)); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkWide50_BatchInsert100(b *testing.B) {
	const batchSize = 100

	b.Run("za", func(b *testing.B) {
		mcon := setupWideZA(b)
		items := make([]*WideBenchItem, batchSize)
		for i := 0; i < batchSize; i++ {
			rec := &WideBenchItem{}
			populateWideZA(rec, i)
			items[i] = rec
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			err := za.InsertNewMany(mcon, items, func(a *WideBenchItem) []za.Field {
				return a.payloadFields()
			}, "", nil)
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("gorm", func(b *testing.B) {
		db := setupWideGORM(b)
		items := make([]WideGormItem, batchSize)
		for i := 0; i < batchSize; i++ {
			populateWideGORM(&items[i], i)
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			for j := range items {
				items[j].ID = za.NewULIDString()
			}
			if err := db.Create(&items).Error; err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("ent", func(b *testing.B) {
		client := setupENT(b)
		ctx := context.Background()

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			builders := make([]*ent.WideItemCreate, batchSize)
			for j := 0; j < batchSize; j++ {
				builders[j] = client.WideItem.Create().
					SetID(za.NewULIDString()).
					SetName(fmt.Sprintf("batch_%d", j)).
					SetCategory("cat_1").
					SetQty(int64(j)).
					SetNotes("benchmark row payload").
					SetF01("v01").
					SetF02("v02").
					SetF03("v03").
					SetF04("v04").
					SetF05("v05").
					SetF23(int64(j)).
					SetF43(int64(j + 43))
			}
			if _, err := client.WideItem.CreateBulk(builders...).Save(ctx); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("laravel", func(b *testing.B) {
		ctx := setupWideLaravel(b)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			items := make([]LaravelWideItem, batchSize)
			for j := 0; j < batchSize; j++ {
				items[j] = makeLaravelWideItem(j)
			}
			if err := model.InsertMany(ctx, items); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("raw_sql", func(b *testing.B) {
		mcon := setupWideZA(b)
		db := mcon.SQLDB
		const rowPlaceholders = "(?, '', '', ?, ?, ?, ?, ?, ?, ?, ?, ?, '', '', '', '', '', '', '', '', '', '', '', '', '', '', '', '', '', ?, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, ?)"
		var qb strings.Builder
		qb.WriteString("INSERT INTO wide_bench_item (" + wideSelectCols + ") VALUES ")
		for j := 0; j < batchSize; j++ {
			if j > 0 {
				qb.WriteByte(',')
			}
			qb.WriteString(rowPlaceholders)
		}
		q := qb.String()
		args := make([]any, batchSize*12)
		for j := 0; j < batchSize; j++ {
			base := j * 12
			args[base+1] = fmt.Sprintf("batch_%d", j)
			args[base+2] = "cat_1"
			args[base+3] = int64(j)
			args[base+4] = "benchmark row payload"
			args[base+5] = "v01"
			args[base+6] = "v02"
			args[base+7] = "v03"
			args[base+8] = "v04"
			args[base+9] = "v05"
			args[base+10] = int64(j)
			args[base+11] = int64(j + 43)
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			for j := 0; j < batchSize; j++ {
				args[j*12] = za.NewULIDString()
			}
			if _, err := db.Exec(q, args...); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkWide50_SelectByPK(b *testing.B) {
	b.Run("za", func(b *testing.B) {
		mcon := setupWideZA(b)
		targetID, _ := seedWideZA(b, mcon, 1000)
		tmplt := &WideBenchItem{}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			takl := za.NewQuery(mcon, tmplt)
			takl.S.WhereEq(&tmplt.ID, targetID)
			got, err := za.First(takl)
			if err != nil {
				b.Fatal(err)
			}
			if got.GetID() != targetID {
				b.Fatalf("expected %s, got %s", targetID, got.GetID())
			}
		}
	})

	b.Run("gorm", func(b *testing.B) {
		db := setupWideGORM(b)
		targetID := seedWideGORM(b, db, 1000)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var got WideGormItem
			if err := db.First(&got, "id = ?", targetID).Error; err != nil {
				b.Fatal(err)
			}
			if got.ID != targetID {
				b.Fatalf("expected %s, got %s", targetID, got.ID)
			}
		}
	})

	b.Run("ent", func(b *testing.B) {
		client := setupENT(b)
		targetID := seedWideENT(b, client, 1000)
		ctx := context.Background()

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			got, err := client.WideItem.Get(ctx, targetID)
			if err != nil {
				b.Fatal(err)
			}
			if got.ID != targetID {
				b.Fatalf("expected %s, got %s", targetID, got.ID)
			}
		}
	})

	b.Run("laravel", func(b *testing.B) {
		ctx := setupWideLaravel(b)
		targetID := seedWideLaravel(b, ctx, 1000)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			got, err := model.Find[LaravelWideItem](ctx, targetID)
			if err != nil {
				b.Fatal(err)
			}
			if got.ID != targetID {
				b.Fatalf("expected %s, got %s", targetID, got.ID)
			}
		}
	})

	b.Run("raw_sql", func(b *testing.B) {
		mcon := setupWideZA(b)
		targetID, _ := seedWideZA(b, mcon, 1000)
		db := mcon.SQLDB
		const q = "SELECT " + wideSelectCols + " FROM wide_bench_item WHERE gana = ? LIMIT 1"

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var r rawWideBenchRow
			if err := db.QueryRow(q, targetID).Scan(r.scanPtrs()...); err != nil {
				b.Fatal(err)
			}
			if r.IDField != targetID {
				b.Fatalf("expected %s, got %s", targetID, r.IDField)
			}
		}
	})
}

func BenchmarkWide50_SelectFiltered100(b *testing.B) {
	b.Run("za", func(b *testing.B) {
		mcon := setupWideZA(b)
		seedWideZA(b, mcon, 1000)
		tmplt := &WideBenchItem{}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			takl := za.NewQuery(mcon, tmplt)
			takl.S.Limit = 100
			takl.S.WhereEq(&tmplt.Category, "cat_3")
			items := za.Get2(takl)
			if len(items) != 100 {
				b.Fatalf("expected 100 rows, got %d", len(items))
			}
		}
	})

	b.Run("gorm", func(b *testing.B) {
		db := setupWideGORM(b)
		seedWideGORM(b, db, 1000)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var items []WideGormItem
			if err := db.Where("category = ?", "cat_3").Limit(100).Find(&items).Error; err != nil {
				b.Fatal(err)
			}
			if len(items) != 100 {
				b.Fatalf("expected 100 rows, got %d", len(items))
			}
		}
	})

	b.Run("ent", func(b *testing.B) {
		client := setupENT(b)
		seedWideENT(b, client, 1000)
		ctx := context.Background()

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			items, err := client.WideItem.Query().
				Where(wideitem.CategoryEQ("cat_3")).
				Limit(100).
				All(ctx)
			if err != nil {
				b.Fatal(err)
			}
			if len(items) != 100 {
				b.Fatalf("expected 100 rows, got %d", len(items))
			}
		}
	})

	b.Run("laravel", func(b *testing.B) {
		ctx := setupWideLaravel(b)
		seedWideLaravel(b, ctx, 1000)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			items, err := model.Query[LaravelWideItem]().
				Where("category", "=", "cat_3").
				Limit(100).
				Get(ctx)
			if err != nil {
				b.Fatal(err)
			}
			if len(items) != 100 {
				b.Fatalf("expected 100 rows, got %d", len(items))
			}
		}
	})

	b.Run("raw_sql", func(b *testing.B) {
		mcon := setupWideZA(b)
		seedWideZA(b, mcon, 1000)
		db := mcon.SQLDB
		const q = "SELECT " + wideSelectCols + " FROM wide_bench_item WHERE category = ? LIMIT 100"

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rows, err := db.Query(q, "cat_3")
			if err != nil {
				b.Fatal(err)
			}
			items, err := scanRawWideRows(rows, 100)
			if err != nil {
				b.Fatal(err)
			}
			if len(items) != 100 {
				b.Fatalf("expected 100 rows, got %d", len(items))
			}
		}
	})
}

func BenchmarkWide50_Select1000(b *testing.B) {
	b.Run("za", func(b *testing.B) {
		mcon := setupWideZA(b)
		seedWideZA(b, mcon, 1000)
		tmplt := &WideBenchItem{}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			takl := za.NewQuery(mcon, tmplt)
			takl.S.Limit = 1000
			items := za.Get2(takl)
			if len(items) != 1000 {
				b.Fatalf("expected 1000 rows, got %d", len(items))
			}
		}
	})

	b.Run("gorm", func(b *testing.B) {
		db := setupWideGORM(b)
		seedWideGORM(b, db, 1000)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var items []WideGormItem
			if err := db.Limit(1000).Find(&items).Error; err != nil {
				b.Fatal(err)
			}
			if len(items) != 1000 {
				b.Fatalf("expected 1000 rows, got %d", len(items))
			}
		}
	})

	b.Run("ent", func(b *testing.B) {
		client := setupENT(b)
		seedWideENT(b, client, 1000)
		ctx := context.Background()

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			items, err := client.WideItem.Query().
				Limit(1000).
				All(ctx)
			if err != nil {
				b.Fatal(err)
			}
			if len(items) != 1000 {
				b.Fatalf("expected 1000 rows, got %d", len(items))
			}
		}
	})

	b.Run("laravel", func(b *testing.B) {
		ctx := setupWideLaravel(b)
		seedWideLaravel(b, ctx, 1000)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			items, err := model.Query[LaravelWideItem]().
				Limit(1000).
				Get(ctx)
			if err != nil {
				b.Fatal(err)
			}
			if len(items) != 1000 {
				b.Fatalf("expected 1000 rows, got %d", len(items))
			}
		}
	})

	b.Run("raw_sql", func(b *testing.B) {
		mcon := setupWideZA(b)
		seedWideZA(b, mcon, 1000)
		db := mcon.SQLDB
		const q = "SELECT " + wideSelectCols + " FROM wide_bench_item LIMIT 1000"

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rows, err := db.Query(q)
			if err != nil {
				b.Fatal(err)
			}
			items, err := scanRawWideRows(rows, 1000)
			if err != nil {
				b.Fatal(err)
			}
			if len(items) != 1000 {
				b.Fatalf("expected 1000 rows, got %d", len(items))
			}
		}
	})
}

func BenchmarkWide50_Update(b *testing.B) {
	b.Run("za", func(b *testing.B) {
		mcon := setupWideZA(b)
		_, targetItem := seedWideZA(b, mcon, 100)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			targetItem.Qty.Value = int64(i)
			if err := za.Update(targetItem, &targetItem.Qty); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("gorm", func(b *testing.B) {
		db := setupWideGORM(b)
		targetID := seedWideGORM(b, db, 100)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := db.Model(&WideGormItem{}).Where("id = ?", targetID).Update("qty", int64(i)).Error; err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("ent", func(b *testing.B) {
		client := setupENT(b)
		targetID := seedWideENT(b, client, 100)
		ctx := context.Background()

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := client.WideItem.UpdateOneID(targetID).SetQty(int64(i)).Exec(ctx); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("laravel", func(b *testing.B) {
		ctx := setupWideLaravel(b)
		targetID := seedWideLaravel(b, ctx, 100)
		got := LaravelWideItem{ID: targetID}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := model.Update(ctx, &got, db.Values{"qty": int64(i)}); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("raw_sql", func(b *testing.B) {
		mcon := setupWideZA(b)
		targetID, _ := seedWideZA(b, mcon, 100)
		db := mcon.SQLDB
		const q = "UPDATE wide_bench_item SET qty = ? WHERE gana = ?"

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := db.Exec(q, int64(i), targetID); err != nil {
				b.Fatal(err)
			}
		}
	})
}
