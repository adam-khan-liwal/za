package za_comparison

import (
	"context"
	"fmt"
	"za"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"
)

// LaravelItem is the go.laravel.com/model struct matching BenchItem, GormItem, and ent.Item.
type LaravelItem struct {
	ID       string `db:"id"`
	SisNith  string `db:"sis_nith"`
	SmwnNith string `db:"smwn_nith"`
	Name     string `db:"name"`
	Category string `db:"category"`
	Qty      int64  `db:"qty"`
	Notes    string `db:"notes"`
}

func (LaravelItem) TableName() string { return "laravel_items" }

// LaravelWideItem is the 50-field go.laravel.com/model struct matching WideBenchItem, WideGormItem, and ent.WideItem.
type LaravelWideItem struct {
	ID       string `db:"id"`
	SisNith  string `db:"sis_nith"`
	SmwnNith string `db:"smwn_nith"`
	Name     string `db:"name"`
	Category string `db:"category"`
	Qty      int64  `db:"qty"`
	Notes    string `db:"notes"`

	F01 string `db:"f01"`
	F02 string `db:"f02"`
	F03 string `db:"f03"`
	F04 string `db:"f04"`
	F05 string `db:"f05"`
	F06 string `db:"f06"`
	F07 string `db:"f07"`
	F08 string `db:"f08"`
	F09 string `db:"f09"`
	F10 string `db:"f10"`
	F11 string `db:"f11"`
	F12 string `db:"f12"`
	F13 string `db:"f13"`
	F14 string `db:"f14"`
	F15 string `db:"f15"`
	F16 string `db:"f16"`
	F17 string `db:"f17"`
	F18 string `db:"f18"`
	F19 string `db:"f19"`
	F20 string `db:"f20"`
	F21 string `db:"f21"`
	F22 string `db:"f22"`

	F23 int64 `db:"f23"`
	F24 int64 `db:"f24"`
	F25 int64 `db:"f25"`
	F26 int64 `db:"f26"`
	F27 int64 `db:"f27"`
	F28 int64 `db:"f28"`
	F29 int64 `db:"f29"`
	F30 int64 `db:"f30"`
	F31 int64 `db:"f31"`
	F32 int64 `db:"f32"`
	F33 int64 `db:"f33"`
	F34 int64 `db:"f34"`
	F35 int64 `db:"f35"`
	F36 int64 `db:"f36"`
	F37 int64 `db:"f37"`
	F38 int64 `db:"f38"`
	F39 int64 `db:"f39"`
	F40 int64 `db:"f40"`
	F41 int64 `db:"f41"`
	F42 int64 `db:"f42"`
	F43 int64 `db:"f43"`
}

func (LaravelWideItem) TableName() string { return "laravel_wide_items" }

// LaravelParent is the parent go.laravel.com/model struct for preload and sub-item benchmarks.
type LaravelParent struct {
	ID       string         `db:"id"`
	SisNith  string         `db:"sis_nith"`
	SmwnNith string         `db:"smwn_nith"`
	Name     string         `db:"name"`
	Category string         `db:"category"`
	Children []LaravelChild `model:"has_many,foreign_key=parent_id,local_key=id"`
}

func (LaravelParent) TableName() string { return "laravel_parents" }

// LaravelChild is the child go.laravel.com/model struct for preload and sub-item benchmarks.
type LaravelChild struct {
	ID       string         `db:"id"`
	SisNith  string         `db:"sis_nith"`
	SmwnNith string         `db:"smwn_nith"`
	Name     string         `db:"name"`
	Qty      int64          `db:"qty"`
	Notes    string         `db:"notes"`
	ParentID string         `db:"parent_id"`
	Parent   *LaravelParent `model:"belongs_to,foreign_key=parent_id,owner_key=id"`
}

func (LaravelChild) TableName() string { return "laravel_children" }

func openLaravelSQLite(tb testing.TB, name string, ddls ...string) context.Context {
	tb.Helper()

	dbPath := filepath.Join(tb.TempDir(), name+".db")
	conn, err := db.Open(db.Config{
		URL:            "sqlite:" + dbPath,
		MaxConnections: 1,
	}, sqlite.Driver)
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() {
		_ = conn.Close()
	})

	ctx := conn.Context(context.Background())
	if _, err := conn.Exec(ctx, "PRAGMA journal_mode=WAL;"); err != nil {
		tb.Fatal(err)
	}
	for _, ddl := range ddls {
		if _, err := conn.Exec(ctx, ddl); err != nil {
			tb.Fatal(err)
		}
	}
	return ctx
}

func setupLaravel(tb testing.TB) context.Context {
	tb.Helper()
	return openLaravelSQLite(tb, "bench_laravel",
		`CREATE TABLE IF NOT EXISTS laravel_items (
			id TEXT PRIMARY KEY,
			sis_nith TEXT NOT NULL DEFAULT '',
			smwn_nith TEXT NOT NULL DEFAULT '',
			name VARCHAR(100) NOT NULL,
			category VARCHAR(100) NOT NULL,
			qty INTEGER NOT NULL,
			notes TEXT NOT NULL DEFAULT ''
		)`,
	)
}

func seedLaravel(tb testing.TB, ctx context.Context, count int) string {
	tb.Helper()

	items := make([]LaravelItem, count)
	for i := 0; i < count; i++ {
		items[i] = LaravelItem{
			ID:       za.NewULIDString(),
			Name:     fmt.Sprintf("item_%04d", i),
			Category: fmt.Sprintf("cat_%d", i%10),
			Qty:      int64(i * 3),
			Notes:    "benchmark row payload",
		}
	}
	for start := 0; start < len(items); start += 100 {
		end := start + 100
		if end > len(items) {
			end = len(items)
		}
		if err := model.InsertMany(ctx, items[start:end]); err != nil {
			tb.Fatal(err)
		}
	}
	return items[count/2].ID
}

func setupWideLaravel(tb testing.TB) context.Context {
	tb.Helper()

	var cols strings.Builder
	for i := 1; i <= 22; i++ {
		cols.WriteString(fmt.Sprintf(", f%02d VARCHAR(100) NOT NULL DEFAULT ''", i))
	}
	for i := 23; i <= 43; i++ {
		cols.WriteString(fmt.Sprintf(", f%02d INTEGER NOT NULL DEFAULT 0", i))
	}
	ddl := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS laravel_wide_items (
		id TEXT PRIMARY KEY,
		sis_nith TEXT NOT NULL DEFAULT '',
		smwn_nith TEXT NOT NULL DEFAULT '',
		name VARCHAR(100) NOT NULL,
		category VARCHAR(100) NOT NULL,
		qty INTEGER NOT NULL,
		notes TEXT NOT NULL DEFAULT ''%s
	)`, cols.String())

	return openLaravelSQLite(tb, "bench_wide_laravel", ddl)
}

func makeLaravelWideItem(i int) LaravelWideItem {
	return LaravelWideItem{
		ID:       za.NewULIDString(),
		Name:     fmt.Sprintf("item_%04d", i),
		Category: fmt.Sprintf("cat_%d", i%10),
		Qty:      int64(i * 3),
		Notes:    "benchmark row payload",
		F01:      "v01", F02: "v02", F03: "v03", F04: "v04", F05: "v05",
		F06: "v06", F07: "v07", F08: "v08", F09: "v09", F10: "v10",
		F11: "v11", F12: "v12", F13: "v13", F14: "v14", F15: "v15",
		F16: "v16", F17: "v17", F18: "v18", F19: "v19", F20: "v20",
		F21: "v21", F22: "v22",
		F23: int64(i + 1), F24: int64(i + 2), F25: int64(i + 3), F26: int64(i + 4),
		F27: int64(i + 5), F28: int64(i + 6), F29: int64(i + 7), F30: int64(i + 8),
		F31: int64(i + 9), F32: int64(i + 10), F33: int64(i + 11), F34: int64(i + 12),
		F35: int64(i + 13), F36: int64(i + 14), F37: int64(i + 15), F38: int64(i + 16),
		F39: int64(i + 17), F40: int64(i + 18), F41: int64(i + 19), F42: int64(i + 20),
		F43: int64(i + 21),
	}
}

func seedWideLaravel(tb testing.TB, ctx context.Context, count int) string {
	tb.Helper()

	items := make([]LaravelWideItem, count)
	for i := 0; i < count; i++ {
		items[i] = makeLaravelWideItem(i)
	}
	for start := 0; start < len(items); start += 10 {
		end := start + 10
		if end > len(items) {
			end = len(items)
		}
		if err := model.InsertMany(ctx, items[start:end]); err != nil {
			tb.Fatal(err)
		}
	}
	return items[count/2].ID
}

func setupRelationLaravel(tb testing.TB) context.Context {
	tb.Helper()
	return openLaravelSQLite(tb, "bench_rel_laravel",
		`CREATE TABLE IF NOT EXISTS laravel_parents (
			id TEXT PRIMARY KEY,
			sis_nith TEXT NOT NULL DEFAULT '',
			smwn_nith TEXT NOT NULL DEFAULT '',
			name VARCHAR(100) NOT NULL,
			category VARCHAR(100) NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS laravel_children (
			id TEXT PRIMARY KEY,
			sis_nith TEXT NOT NULL DEFAULT '',
			smwn_nith TEXT NOT NULL DEFAULT '',
			name VARCHAR(100) NOT NULL,
			qty INTEGER NOT NULL,
			notes TEXT NOT NULL DEFAULT '',
			parent_id TEXT NOT NULL DEFAULT ''
		)`,
	)
}

func seedRelationLaravel(tb testing.TB, ctx context.Context, parentCount, childrenPerParent int) {
	tb.Helper()

	parents := make([]LaravelParent, parentCount)
	children := make([]LaravelChild, 0, parentCount*childrenPerParent)
	for p := 0; p < parentCount; p++ {
		pid := za.NewULIDString()
		parents[p] = LaravelParent{
			ID:       pid,
			Name:     fmt.Sprintf("parent_%04d", p),
			Category: fmt.Sprintf("cat_%d", p%10),
		}
		for c := 0; c < childrenPerParent; c++ {
			children = append(children, LaravelChild{
				ID:       za.NewULIDString(),
				Name:     fmt.Sprintf("child_%04d_%02d", p, c),
				Qty:      int64(p*childrenPerParent + c),
				Notes:    "benchmark child payload",
				ParentID: pid,
			})
		}
	}
	for start := 0; start < len(parents); start += 100 {
		end := start + 100
		if end > len(parents) {
			end = len(parents)
		}
		if err := model.InsertMany(ctx, parents[start:end]); err != nil {
			tb.Fatal(err)
		}
	}
	for start := 0; start < len(children); start += 100 {
		end := start + 100
		if end > len(children) {
			end = len(children)
		}
		if err := model.InsertMany(ctx, children[start:end]); err != nil {
			tb.Fatal(err)
		}
	}
}
