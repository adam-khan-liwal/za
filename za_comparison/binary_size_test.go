package za_comparison

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var binarySizeTableCounts = []int{1, 10, 25, 50, 100}

// TestBinarySizeScaling measures compiled binary sizes (default and -ldflags="-s -w" stripped)
// across za, gorm, ent, and raw_sql for 1, 10, 25, 50, and 100 table structs.
func TestBinarySizeScaling(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping binary size scaling test in -short mode")
	}

	results := runBinarySizeSuite(t, binarySizeTableCounts)
	t.Logf("\n%s", formatBinarySizeTable(results))
}

// BenchmarkBinarySize benchmarks compiled binary size across ORMs for up to 100 table structs.
// Run with: go test -tags=ulidstr -bench=BenchmarkBinarySize -benchtime=1x -run=^$ .
func BenchmarkBinarySize(b *testing.B) {
	results := runBinarySizeSuite(b, binarySizeTableCounts)
	for _, r := range results {
		name := fmt.Sprintf("%s/tables_%03d", r.orm, r.tableCount)
		b.Run(name, func(b *testing.B) {
			b.ReportMetric(float64(r.sizeBytes), "bytes")
			b.ReportMetric(float64(r.strippedBytes), "stripped_bytes")
			b.ReportMetric(float64(r.sizeBytes)/(1024*1024), "MB")
			b.ReportMetric(float64(r.strippedBytes)/(1024*1024), "stripped_MB")
		})
	}
	b.Logf("\n%s", formatBinarySizeTable(results))
}

type binarySizeResult struct {
	orm           string
	tableCount    int
	sizeBytes     int64
	strippedBytes int64
}

func runBinarySizeSuite(tb testing.TB, counts []int) []binarySizeResult {
	tb.Helper()

	zaDir, err := filepath.Abs("..")
	if err != nil {
		tb.Fatal(err)
	}
	goModBytes, err := os.ReadFile("go.mod")
	if err != nil {
		tb.Fatal(err)
	}
	goSumBytes, err := os.ReadFile("go.sum")
	if err != nil {
		tb.Fatal(err)
	}

	// Prepare a portable go.mod for temp build directories.
	modText := string(goModBytes)
	modText = strings.ReplaceAll(modText, "\tgithub.com/go-swagno/swagno => ../../../swagno\n", "")
	modText = strings.ReplaceAll(modText, "za => ..", "za => "+zaDir)

	goBin, err := exec.LookPath("go")
	if err != nil {
		if _, statErr := os.Stat("/usr/local/go/bin/go"); statErr == nil {
			goBin = "/usr/local/go/bin/go"
		} else {
			tb.Fatalf("go binary not found: %v", err)
		}
	}

	orms := []string{"raw_sql", "za", "gorm", "ent", "laravel"}
	results := make([]binarySizeResult, 0, len(orms)*len(counts))

	for _, n := range counts {
		for _, orm := range orms {
			workDir := filepath.Join(tb.TempDir(), fmt.Sprintf("%s_%d", orm, n))
			if err := os.MkdirAll(workDir, 0o755); err != nil {
				tb.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(workDir, "go.mod"), []byte(modText), 0o644); err != nil {
				tb.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(workDir, "go.sum"), goSumBytes, 0o644); err != nil {
				tb.Fatal(err)
			}

			switch orm {
			case "raw_sql":
				writeRawSQLBinaryProgram(tb, workDir, n)
			case "za":
				writeZABinaryProgram(tb, workDir, n)
			case "gorm":
				writeGORMBinaryProgram(tb, workDir, n)
			case "ent":
				writeENTBinaryProgram(tb, workDir, n, goBin)
			case "laravel":
				writeLaravelBinaryProgram(tb, workDir, n)
			}

			unstrippedPath := filepath.Join(workDir, "app")
			strippedPath := filepath.Join(workDir, "app_stripped")

			buildBinary(tb, goBin, workDir, unstrippedPath, "")
			buildBinary(tb, goBin, workDir, strippedPath, "-s -w")

			unstrippedInfo, err := os.Stat(unstrippedPath)
			if err != nil {
				tb.Fatal(err)
			}
			strippedInfo, err := os.Stat(strippedPath)
			if err != nil {
				tb.Fatal(err)
			}

			results = append(results, binarySizeResult{
				orm:           orm,
				tableCount:    n,
				sizeBytes:     unstrippedInfo.Size(),
				strippedBytes: strippedInfo.Size(),
			})

			_ = os.RemoveAll(workDir)
		}
	}

	return results
}

func buildBinary(tb testing.TB, goBin, workDir, outPath, ldflags string) {
	tb.Helper()

	args := []string{"build", "-tags=ulidstr", "-o", outPath}
	if ldflags != "" {
		args = append(args, "-ldflags="+ldflags)
	}
	args = append(args, ".")

	cmd := exec.Command(goBin, args...)
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		tb.Fatalf("go build (%s, ldflags=%q) failed: %v\n%s", workDir, ldflags, err, out.String())
	}
}

func formatBinarySizeTable(results []binarySizeResult) string {
	var sb strings.Builder
	sb.WriteString("ORM      | Tables | Binary Size (MB) | Stripped (-s -w) (MB) | Binary Bytes | Stripped Bytes\n")
	sb.WriteString("---------|--------|------------------|-----------------------|--------------|---------------\n")
	for _, r := range results {
		sb.WriteString(fmt.Sprintf(
			"%-8s | %6d | %16.2f | %21.2f | %12d | %14d\n",
			r.orm,
			r.tableCount,
			float64(r.sizeBytes)/(1024*1024),
			float64(r.strippedBytes)/(1024*1024),
			r.sizeBytes,
			r.strippedBytes,
		))
	}
	return sb.String()
}

func writeRawSQLBinaryProgram(tb testing.TB, workDir string, n int) {
	tb.Helper()

	var sb strings.Builder
	sb.WriteString(`package main

import (
	"database/sql"
	"fmt"
	_ "modernc.org/sqlite"
)

`)
	for i := 1; i <= n; i++ {
		sb.WriteString(fmt.Sprintf(`type RawTable%03d struct {
	ID       string
	SisNith  string
	SmwnNith string
	Name     string
	Category string
	Qty      int64
	Notes    string
}

`, i))
	}

	sb.WriteString(`func main() {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		panic(err)
	}
	defer db.Close()

`)
	for i := 1; i <= n; i++ {
		sb.WriteString(fmt.Sprintf(`	if _, err := db.Exec("CREATE TABLE IF NOT EXISTS table_%03d (id TEXT PRIMARY KEY, sis_nith TEXT, smwn_nith TEXT, name TEXT, category TEXT, qty INTEGER, notes TEXT)"); err != nil {
		panic(err)
	}
	if _, err := db.Exec("INSERT INTO table_%03d (id, sis_nith, smwn_nith, name, category, qty, notes) VALUES (?, '', '', ?, ?, ?, ?)", fmt.Sprintf("id_%d"), "item", "cat", %d, "notes"); err != nil {
		panic(err)
	}
	{
		rows, err := db.Query("SELECT id, sis_nith, smwn_nith, name, category, qty, notes FROM table_%03d LIMIT 10")
		if err != nil {
			panic(err)
		}
		var out []RawTable%03d
		for rows.Next() {
			var r RawTable%03d
			_ = rows.Scan(&r.ID, &r.SisNith, &r.SmwnNith, &r.Name, &r.Category, &r.Qty, &r.Notes)
			out = append(out, r)
		}
		_ = rows.Close()
		_ = len(out)
	}
`, i, i, i, i, i, i, i))
	}
	sb.WriteString("}\n")

	if err := os.WriteFile(filepath.Join(workDir, "main.go"), []byte(sb.String()), 0o644); err != nil {
		tb.Fatal(err)
	}
}

func writeZABinaryProgram(tb testing.TB, workDir string, n int) {
	tb.Helper()

	var sb strings.Builder
	sb.WriteString(`package main

import (
	"za"
	"os"
)

type nameFld struct{ za.TextFieldVarchar100 }
func (nameFld) FieldName() string { return "name" }

type categoryFld struct{ za.TextFieldVarchar100 }
func (categoryFld) FieldName() string { return "category" }

type qtyFld struct{ za.IntegerField }
func (qtyFld) FieldName() string { return "qty" }

type notesFld struct{ za.TextField }
func (notesFld) FieldName() string { return "notes" }

`)
	for i := 1; i <= n; i++ {
		sb.WriteString(fmt.Sprintf(`type ZaTable%03d struct {
	za.DBItem
	za.Model[*ZaTable%03d]
	Name     nameFld
	Category categoryFld
	Qty      qtyFld
	Notes    notesFld
}

func (d *ZaTable%03d) CustomTableName() string               { return "za_table_%03d" }
func (d *ZaTable%03d) TableJoin() []za.TableJoinI            { return nil }
func (d *ZaTable%03d) GetName(_ za.DBItemI, _ string) string { return d.Name.Value }
func (d *ZaTable%03d) NewInstance() *ZaTable%03d             { return &ZaTable%03d{} }
func (d *ZaTable%03d) SelectFields() []za.Field {
	return []za.Field{&d.ID, &d.CreatedAt, &d.UpdatedAt, &d.Name, &d.Category, &d.Qty, &d.Notes}
}

`, i, i, i, i, i, i, i, i, i, i))
	}

	sb.WriteString(`func main() {
	tmpDir, err := os.MkdirTemp("", "za_binsize_*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmpDir)

	mcon := za.NewDBConnection(&za.DBConnection{DBName: "binsize", IsSQLite: true})
	mcon.ConnectSQLitePath(tmpDir)
	defer mcon.Close()

`)
	for i := 1; i <= n; i++ {
		sb.WriteString(fmt.Sprintf(`	if err := mcon.CreateOrUpdateTable(za.TableName(&ZaTable%03d{}), &ZaTable%03d{}); err != nil {
		panic(err)
	}
	{
		rec := &ZaTable%03d{}
		rec.Name.Value = "item"
		rec.Category.Value = "cat"
		rec.Qty.Value = %d
		rec.Notes.Value = "notes"
		if err := za.InsertFull(mcon, rec); err != nil {
			panic(err)
		}
		q := za.NewQuery(mcon, &ZaTable%03d{})
		q.S.Limit = 10
		rows, err := za.Get(q)
		if err != nil {
			panic(err)
		}
		_ = len(rows)
	}
`, i, i, i, i, i))
	}
	sb.WriteString("}\n")

	if err := os.WriteFile(filepath.Join(workDir, "main.go"), []byte(sb.String()), 0o644); err != nil {
		tb.Fatal(err)
	}
}

func writeGORMBinaryProgram(tb testing.TB, workDir string, n int) {
	tb.Helper()

	var sb strings.Builder
	sb.WriteString(`package main

import (
	"database/sql"
	"fmt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	_ "modernc.org/sqlite"
)

`)
	for i := 1; i <= n; i++ {
		sb.WriteString(fmt.Sprintf(`type GormTable%03d struct {
	ID       string `+"`gorm:\"column:id;primaryKey;type:text\"`"+`
	SisNith  string `+"`gorm:\"column:sis_nith;type:text\"`"+`
	SmwnNith string `+"`gorm:\"column:smwn_nith;type:text\"`"+`
	Name     string `+"`gorm:\"column:name;type:varchar(100)\"`"+`
	Category string `+"`gorm:\"column:category;type:varchar(100)\"`"+`
	Qty      int64  `+"`gorm:\"column:qty\"`"+`
	Notes    string `+"`gorm:\"column:notes;type:text\"`"+`
}

func (GormTable%03d) TableName() string { return "gorm_table_%03d" }

`, i, i, i))
	}

	sb.WriteString(`func main() {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		panic(err)
	}
	defer sqlDB.Close()

	db, err := gorm.Open(sqlite.New(sqlite.Config{
		DriverName: "sqlite",
		Conn:       sqlDB,
	}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		panic(err)
	}

`)
	for i := 1; i <= n; i++ {
		sb.WriteString(fmt.Sprintf(`	if err := db.AutoMigrate(&GormTable%03d{}); err != nil {
		panic(err)
	}
	if err := db.Create(&GormTable%03d{ID: fmt.Sprintf("id_%d"), Name: "item", Category: "cat", Qty: %d, Notes: "notes"}).Error; err != nil {
		panic(err)
	}
	{
		var rows []GormTable%03d
		if err := db.Limit(10).Find(&rows).Error; err != nil {
			panic(err)
		}
		_ = len(rows)
	}
`, i, i, i, i, i))
	}
	sb.WriteString("}\n")

	if err := os.WriteFile(filepath.Join(workDir, "main.go"), []byte(sb.String()), 0o644); err != nil {
		tb.Fatal(err)
	}
}

func writeENTBinaryProgram(tb testing.TB, workDir string, n int, goBin string) {
	tb.Helper()

	schemaDir := filepath.Join(workDir, "ent", "schema")
	if err := os.MkdirAll(schemaDir, 0o755); err != nil {
		tb.Fatal(err)
	}

	for i := 1; i <= n; i++ {
		schemaSrc := fmt.Sprintf(`package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

type EntTable%03d struct {
	ent.Schema
}

func (EntTable%03d) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").Unique().Immutable(),
		field.String("sis_nith").Default(""),
		field.String("smwn_nith").Default(""),
		field.String("name"),
		field.String("category"),
		field.Int64("qty"),
		field.String("notes").Default(""),
	}
}
`, i, i)
		if err := os.WriteFile(filepath.Join(schemaDir, fmt.Sprintf("table_%03d.go", i)), []byte(schemaSrc), 0o644); err != nil {
			tb.Fatal(err)
		}
	}

	// Run ent codegen: prefer ENTGEN_BIN if set, else `go run -mod=mod entgo.io/ent/cmd/ent generate`.
	var cmd *exec.Cmd
	if entgenBin := os.Getenv("ENTGEN_BIN"); entgenBin != "" {
		cmd = exec.Command(entgenBin, "./ent/schema")
	} else {
		cmd = exec.Command(goBin, "run", "-mod=mod", "entgo.io/ent/cmd/ent", "generate", "./ent/schema")
	}
	cmd.Dir = workDir
	goBinDir := filepath.Dir(goBin)
	cmd.Env = append(os.Environ(), "GOWORK=off", "PATH="+goBinDir+":"+os.Getenv("PATH"))
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		tb.Fatalf("ent codegen (%s) failed: %v\n%s", workDir, err, out.String())
	}

	var sb strings.Builder
	sb.WriteString(`package main

import (
	"context"
	"database/sql"
	"fmt"
	"za/za_comparison/ent"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"
)

func main() {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		panic(err)
	}
	defer sqlDB.Close()

	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, sqlDB)))
	defer client.Close()

	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		panic(err)
	}

`)
	for i := 1; i <= n; i++ {
		sb.WriteString(fmt.Sprintf(`	if err := client.EntTable%03d.Create().
		SetID(fmt.Sprintf("id_%d")).
		SetName("item").
		SetCategory("cat").
		SetQty(%d).
		SetNotes("notes").
		Exec(ctx); err != nil {
		panic(err)
	}
	{
		rows, err := client.EntTable%03d.Query().Limit(10).All(ctx)
		if err != nil {
			panic(err)
		}
		_ = len(rows)
	}
`, i, i, i, i))
	}
	sb.WriteString("}\n")

	if err := os.WriteFile(filepath.Join(workDir, "main.go"), []byte(sb.String()), 0o644); err != nil {
		tb.Fatal(err)
	}
}

func writeLaravelBinaryProgram(tb testing.TB, workDir string, n int) {
	tb.Helper()

	var sb strings.Builder
	sb.WriteString(`package main

import (
	"context"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"
)

`)
	for i := 1; i <= n; i++ {
		sb.WriteString(fmt.Sprintf(`type LaravelTable%03d struct {
	ID       string `+"`db:\"id\"`"+`
	SisNith  string `+"`db:\"sis_nith\"`"+`
	SmwnNith string `+"`db:\"smwn_nith\"`"+`
	Name     string `+"`db:\"name\"`"+`
	Category string `+"`db:\"category\"`"+`
	Qty      int64  `+"`db:\"qty\"`"+`
	Notes    string `+"`db:\"notes\"`"+`
}

func (LaravelTable%03d) TableName() string { return "laravel_table_%03d" }

`, i, i, i))
	}

	sb.WriteString(`func main() {
	conn, err := db.Open(db.Config{URL: "sqlite::memory:", MaxConnections: 1}, sqlite.Driver)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	ctx := conn.Context(context.Background())

`)
	for i := 1; i <= n; i++ {
		sb.WriteString(fmt.Sprintf(`	if _, err := conn.Exec(ctx, "CREATE TABLE IF NOT EXISTS laravel_table_%03d (id TEXT PRIMARY KEY, sis_nith TEXT, smwn_nith TEXT, name TEXT, category TEXT, qty INTEGER, notes TEXT)"); err != nil {
		panic(err)
	}
	if err := model.Create(ctx, &LaravelTable%03d{ID: fmt.Sprintf("id_%d"), Name: "item", Category: "cat", Qty: %d, Notes: "notes"}); err != nil {
		panic(err)
	}
	{
		rows, err := model.Query[LaravelTable%03d]().Limit(10).Get(ctx)
		if err != nil {
			panic(err)
		}
		_ = len(rows)
	}
`, i, i, i, i, i))
	}
	sb.WriteString("}\n")

	if err := os.WriteFile(filepath.Join(workDir, "main.go"), []byte(sb.String()), 0o644); err != nil {
		tb.Fatal(err)
	}
}
