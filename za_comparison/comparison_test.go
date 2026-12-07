package za_comparison

import (
	"context"
	"database/sql"
	"fmt"
	"za"
	"za/za_comparison/ent"
	"za/za_comparison/ent/item"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type rawBenchRow struct {
	IDField     string
	SisNith  string
	SmwnNith string
	Name     string
	Category string
	Qty      int64
	Notes    string
}

func scanRawBenchRows(rows *sql.Rows, capHint int) ([]rawBenchRow, error) {
	defer rows.Close()
	items := make([]rawBenchRow, 0, capHint)
	for rows.Next() {
		var r rawBenchRow
		if err := rows.Scan(&r.IDField, &r.SisNith, &r.SmwnNith, &r.Name, &r.Category, &r.Qty, &r.Notes); err != nil {
			return nil, err
		}
		items = append(items, r)
	}
	return items, rows.Err()
}

func TestComparisonSanity(t *testing.T) {
	t.Run("za", func(t *testing.T) {
		mcon := setupZA(t)
		targetID, targetItem := seedZA(t, mcon, 20)

		tmplt := &BenchItem{}
		takl := za.NewQuery(mcon, tmplt)
		takl.S.WhereEq(&tmplt.ID, targetID)
		got, err := za.First(takl)
		if err != nil {
			t.Fatalf("za select by pk: %v", err)
		}
		if got.GetID() != targetID {
			t.Fatalf("expected id %s, got %s", targetID, got.GetID())
		}

		targetItem.Qty.Value = 999
		if err := za.Update(targetItem, &targetItem.Qty); err != nil {
			t.Fatalf("za update: %v", err)
		}
	})

	t.Run("gorm", func(t *testing.T) {
		db := setupGORM(t)
		targetID := seedGORM(t, db, 20)

		var got GormItem
		if err := db.First(&got, "id = ?", targetID).Error; err != nil {
			t.Fatalf("gorm select by pk: %v", err)
		}
		if got.ID != targetID {
			t.Fatalf("expected id %s, got %s", targetID, got.ID)
		}

		if err := db.Model(&GormItem{}).Where("id = ?", targetID).Update("qty", 999).Error; err != nil {
			t.Fatalf("gorm update: %v", err)
		}
	})

	t.Run("ent", func(t *testing.T) {
		client := setupENT(t)
		targetID := seedENT(t, client, 20)
		ctx := context.Background()

		got, err := client.Item.Get(ctx, targetID)
		if err != nil {
			t.Fatalf("ent select by pk: %v", err)
		}
		if got.ID != targetID {
			t.Fatalf("expected id %s, got %s", targetID, got.ID)
		}

		if err := client.Item.UpdateOneID(targetID).SetQty(999).Exec(ctx); err != nil {
			t.Fatalf("ent update: %v", err)
		}
	})

	t.Run("laravel", func(t *testing.T) {
		ctx := setupLaravel(t)
		targetID := seedLaravel(t, ctx, 20)

		got, err := model.Find[LaravelItem](ctx, targetID)
		if err != nil {
			t.Fatalf("laravel select by pk: %v", err)
		}
		if got.ID != targetID {
			t.Fatalf("expected id %s, got %s", targetID, got.ID)
		}

		if err := model.Update(ctx, &got, db.Values{"qty": int64(999)}); err != nil {
			t.Fatalf("laravel update: %v", err)
		}
	})
}

func BenchmarkInsert(b *testing.B) {
	b.Run("za", func(b *testing.B) {
		mcon := setupZA(b)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rec := BenchItem{}
			rec.Name.Value = "bench_item"
			rec.Category.Value = "cat_1"
			rec.Qty.Value = int64(i)
			rec.Notes.Value = "benchmark row payload"
			if err := za.InsertFull(mcon, &rec); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("gorm", func(b *testing.B) {
		db := setupGORM(b)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rec := GormItem{
				ID:       za.NewULIDString(),
				Name:     "bench_item",
				Category: "cat_1",
				Qty:      int64(i),
				Notes:    "benchmark row payload",
			}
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
			if err := client.Item.Create().
				SetID(za.NewULIDString()).
				SetName("bench_item").
				SetCategory("cat_1").
				SetQty(int64(i)).
				SetNotes("benchmark row payload").
				Exec(ctx); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("laravel", func(b *testing.B) {
		ctx := setupLaravel(b)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rec := LaravelItem{
				ID:       za.NewULIDString(),
				Name:     "bench_item",
				Category: "cat_1",
				Qty:      int64(i),
				Notes:    "benchmark row payload",
			}
			if err := model.Create(ctx, &rec); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("raw_sql", func(b *testing.B) {
		mcon := setupZA(b)
		db := mcon.SQLDB
		const q = "INSERT INTO bench_item (gana, sis_nith, smwn_nith, name, category, qty, notes) VALUES (?, '', '', ?, ?, ?, ?)"
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := db.Exec(q, za.NewULIDString(), "bench_item", "cat_1", int64(i), "benchmark row payload"); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkBatchInsert100(b *testing.B) {
	const batchSize = 100

	b.Run("za", func(b *testing.B) {
		mcon := setupZA(b)
		items := make([]*BenchItem, batchSize)
		for i := 0; i < batchSize; i++ {
			rec := &BenchItem{}
			rec.Name.Value = fmt.Sprintf("batch_%d", i)
			rec.Category.Value = "cat_1"
			rec.Qty.Value = int64(i)
			rec.Notes.Value = "benchmark row payload"
			items[i] = rec
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			err := za.InsertNewMany(mcon, items, func(a *BenchItem) []za.Field {
				return []za.Field{&a.Name, &a.Category, &a.Qty, &a.Notes}
			}, "", nil)
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("gorm", func(b *testing.B) {
		db := setupGORM(b)
		items := make([]GormItem, batchSize)
		for i := 0; i < batchSize; i++ {
			items[i] = GormItem{
				Name:     fmt.Sprintf("batch_%d", i),
				Category: "cat_1",
				Qty:      int64(i),
				Notes:    "benchmark row payload",
			}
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
			builders := make([]*ent.ItemCreate, batchSize)
			for j := 0; j < batchSize; j++ {
				builders[j] = client.Item.Create().
					SetID(za.NewULIDString()).
					SetName(fmt.Sprintf("batch_%d", j)).
					SetCategory("cat_1").
					SetQty(int64(j)).
					SetNotes("benchmark row payload")
			}
			if _, err := client.Item.CreateBulk(builders...).Save(ctx); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("laravel", func(b *testing.B) {
		ctx := setupLaravel(b)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			items := make([]LaravelItem, batchSize)
			for j := 0; j < batchSize; j++ {
				items[j] = LaravelItem{
					ID:       za.NewULIDString(),
					Name:     fmt.Sprintf("batch_%d", j),
					Category: "cat_1",
					Qty:      int64(j),
					Notes:    "benchmark row payload",
				}
			}
			if err := model.InsertMany(ctx, items); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("raw_sql", func(b *testing.B) {
		mcon := setupZA(b)
		db := mcon.SQLDB
		var qb strings.Builder
		qb.WriteString("INSERT INTO bench_item (gana, sis_nith, smwn_nith, name, category, qty, notes) VALUES ")
		for j := 0; j < batchSize; j++ {
			if j > 0 {
				qb.WriteByte(',')
			}
			qb.WriteString("(?, '', '', ?, ?, ?, ?)")
		}
		q := qb.String()
		args := make([]any, batchSize*5)
		for j := 0; j < batchSize; j++ {
			base := j * 5
			args[base+1] = fmt.Sprintf("batch_%d", j)
			args[base+2] = "cat_1"
			args[base+3] = int64(j)
			args[base+4] = "benchmark row payload"
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			for j := 0; j < batchSize; j++ {
				args[j*5] = za.NewULIDString()
			}
			if _, err := db.Exec(q, args...); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkSelectByPK(b *testing.B) {
	b.Run("za", func(b *testing.B) {
		mcon := setupZA(b)
		targetID, _ := seedZA(b, mcon, 1000)
		tmplt := &BenchItem{}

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
		db := setupGORM(b)
		targetID := seedGORM(b, db, 1000)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var got GormItem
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
		targetID := seedENT(b, client, 1000)
		ctx := context.Background()

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			got, err := client.Item.Get(ctx, targetID)
			if err != nil {
				b.Fatal(err)
			}
			if got.ID != targetID {
				b.Fatalf("expected %s, got %s", targetID, got.ID)
			}
		}
	})

	b.Run("laravel", func(b *testing.B) {
		ctx := setupLaravel(b)
		targetID := seedLaravel(b, ctx, 1000)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			got, err := model.Find[LaravelItem](ctx, targetID)
			if err != nil {
				b.Fatal(err)
			}
			if got.ID != targetID {
				b.Fatalf("expected %s, got %s", targetID, got.ID)
			}
		}
	})

	b.Run("raw_sql", func(b *testing.B) {
		mcon := setupZA(b)
		targetID, _ := seedZA(b, mcon, 1000)
		db := mcon.SQLDB
		const q = "SELECT gana, sis_nith, smwn_nith, name, category, qty, notes FROM bench_item WHERE gana = ? LIMIT 1"

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var r rawBenchRow
			if err := db.QueryRow(q, targetID).Scan(&r.IDField, &r.SisNith, &r.SmwnNith, &r.Name, &r.Category, &r.Qty, &r.Notes); err != nil {
				b.Fatal(err)
			}
			if r.IDField != targetID {
				b.Fatalf("expected %s, got %s", targetID, r.IDField)
			}
		}
	})
}

func BenchmarkSelectFiltered100(b *testing.B) {
	b.Run("za", func(b *testing.B) {
		mcon := setupZA(b)
		seedZA(b, mcon, 1000)
		tmplt := &BenchItem{}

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
		db := setupGORM(b)
		seedGORM(b, db, 1000)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var items []GormItem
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
		seedENT(b, client, 1000)
		ctx := context.Background()

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			items, err := client.Item.Query().
				Where(item.CategoryEQ("cat_3")).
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
		ctx := setupLaravel(b)
		seedLaravel(b, ctx, 1000)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			items, err := model.Query[LaravelItem]().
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
		mcon := setupZA(b)
		seedZA(b, mcon, 1000)
		db := mcon.SQLDB
		const q = "SELECT gana, sis_nith, smwn_nith, name, category, qty, notes FROM bench_item WHERE category = ? LIMIT 100"

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rows, err := db.Query(q, "cat_3")
			if err != nil {
				b.Fatal(err)
			}
			items, err := scanRawBenchRows(rows, 100)
			if err != nil {
				b.Fatal(err)
			}
			if len(items) != 100 {
				b.Fatalf("expected 100 rows, got %d", len(items))
			}
		}
	})
}

func BenchmarkSelect1000(b *testing.B) {
	b.Run("za", func(b *testing.B) {
		mcon := setupZA(b)
		seedZA(b, mcon, 1000)
		tmplt := &BenchItem{}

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
		db := setupGORM(b)
		seedGORM(b, db, 1000)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var items []GormItem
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
		seedENT(b, client, 1000)
		ctx := context.Background()

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			items, err := client.Item.Query().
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
		ctx := setupLaravel(b)
		seedLaravel(b, ctx, 1000)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			items, err := model.Query[LaravelItem]().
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
		mcon := setupZA(b)
		seedZA(b, mcon, 1000)
		db := mcon.SQLDB
		const q = "SELECT gana, sis_nith, smwn_nith, name, category, qty, notes FROM bench_item LIMIT 1000"

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rows, err := db.Query(q)
			if err != nil {
				b.Fatal(err)
			}
			items, err := scanRawBenchRows(rows, 1000)
			if err != nil {
				b.Fatal(err)
			}
			if len(items) != 1000 {
				b.Fatalf("expected 1000 rows, got %d", len(items))
			}
		}
	})
}

func BenchmarkUpdate(b *testing.B) {
	b.Run("za", func(b *testing.B) {
		mcon := setupZA(b)
		_, targetItem := seedZA(b, mcon, 100)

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
		db := setupGORM(b)
		targetID := seedGORM(b, db, 100)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := db.Model(&GormItem{}).Where("id = ?", targetID).Update("qty", int64(i)).Error; err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("ent", func(b *testing.B) {
		client := setupENT(b)
		targetID := seedENT(b, client, 100)
		ctx := context.Background()

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := client.Item.UpdateOneID(targetID).SetQty(int64(i)).Exec(ctx); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("laravel", func(b *testing.B) {
		ctx := setupLaravel(b)
		targetID := seedLaravel(b, ctx, 100)
		got := LaravelItem{ID: targetID}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if err := model.Update(ctx, &got, db.Values{"qty": int64(i)}); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("raw_sql", func(b *testing.B) {
		mcon := setupZA(b)
		targetID, _ := seedZA(b, mcon, 100)
		db := mcon.SQLDB
		const q = "UPDATE bench_item SET qty = ? WHERE gana = ?"

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := db.Exec(q, int64(i), targetID); err != nil {
				b.Fatal(err)
			}
		}
	})
}
