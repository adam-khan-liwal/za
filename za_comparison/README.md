# `za_comparison` — ORM Performance Comparison (`za` vs. `gorm` vs. `ent` vs. `laravel-go`)

This standalone Go module benchmarks [`za`](../README.md) against [GORM](https://gorm.io/), [Ent](https://entgo.io/), and [Laravel Go](https://github.com/laravel/go-framework) (`go.laravel.com`) using the same pure-Go SQLite driver (`modernc.org/sqlite`), WAL journal mode, and `SetMaxOpenConns(1)` connection configuration.

> **Note:** The benchmark code in this module was written completely by AI.

## Benchmarks Included

- **`BenchmarkInsert`** — Single-row insert (`za.NwyWachwhPwrh`, `gorm.DB.Create`, `ent.ItemCreate.Exec`)
- **`BenchmarkBatchInsert100`** — 100-row batch insert (`za.InsertNewMany`, `gorm.DB.Create`, `ent.ItemClient.CreateBulk`)
- **`BenchmarkSelectByPK`** — Single-row primary key lookup (`za.NewQuery` + `za.YwRa`, `gorm.DB.First`, `ent.ItemClient.Get`)
- **`BenchmarkSelectFiltered100`** — Filtered `WHERE category = ? LIMIT 100` query
- **`BenchmarkSelect1000`** — Full 1000-row scan (`za.NewQuery` + `za.Ra`, `gorm.DB.Find`, `ent.ItemClient.Query`)
- **`BenchmarkUpdate`** — Single-field update by primary key (`za.Update`, `gorm.DB.Update`, `ent.ItemClient.UpdateOneID`)
- **`BenchmarkPreload`** — Load 1000 child rows and preload their 100 parent rows (`za.Preload`, `gorm.DB.Preload("Parent")`, `ent.ChildClient.Query().WithParent()`, batched `raw_sql`)
- **`BenchmarkLoadSubItems`** — Load 100 parent rows and preload their 1000 child sub-items (`za.PreloadChildren`, `gorm.DB.Preload("Children")`, `ent.ParentClient.Query().WithChildren()`, batched `raw_sql`)
- **`BenchmarkBinarySize`** / **`TestBinarySizeScaling`** — Compiled binary size (default and `-ldflags="-s -w"` stripped) across `raw_sql`, `za`, `gorm`, and `ent` for 1, 10, 25, 50, and 100 table structs

## Running

From `za/za_comparison/`:

```bash
GOWORK=off go test -tags=ulidstr -short -v ./...
GOWORK=off go test -tags=ulidstr -bench="Benchmark(Insert|BatchInsert100|SelectByPK|SelectFiltered100|Select1000|Update|Preload|LoadSubItems)$" -benchmem -run=^$ ./...
GOWORK=off go test -tags=ulidstr -v -run TestBinarySizeScaling .
GOWORK=off go test -tags=ulidstr -bench=BenchmarkBinarySize -benchtime=1x -run=^$ .
```

To regenerate the `ent` client after modifying `ent/schema/item.go`:

```bash
GOWORK=off go run -mod=mod entgo.io/ent/cmd/ent generate ./ent/schema
```
