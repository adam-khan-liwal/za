package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateFieldsAndTables(t *testing.T) {
	zaDir, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	goModBytes, err := os.ReadFile(filepath.Join(zaDir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	goSumBytes, err := os.ReadFile(filepath.Join(zaDir, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}

	tmpDir := t.TempDir()
	// Build a standalone go.mod that depends on za with all indirect deps from za/go.mod.
	modLines := strings.Split(string(goModBytes), "\n")
	var sb strings.Builder
	sb.WriteString("module zagen_sample\n\ngo 1.27.3\n\n")
	sb.WriteString("replace za => " + zaDir + "\n\n")
	sb.WriteString("require za v0.0.0-00010101000000-000000000000\n")
	for _, line := range modLines {
		if strings.HasPrefix(line, "module ") || strings.HasPrefix(line, "go ") {
			continue
		}
		sb.WriteString(line + "\n")
	}

	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "go.sum"), goSumBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	modelsSrc := `package models

import "za"

type Title struct{ za.TextFieldVarchar100 }
type Qty struct{ za.IntegerField }

type BaseModel struct {
	za.DBItem
}

type Product struct {
	BaseModel
	za.Model[*Product]
	Title Title
	Qty   Qty
}

func (*Product) TableJoin() []za.TableJoinI            { return nil }
func (p *Product) GetName(_ za.DBItemI, _ string) string { return p.Title.Value }
func (*Product) NewInstance() *Product                 { return &Product{} }

type ProductSummary struct {
	za.Model[*ProductSummary]
	Product
	Total Qty
}
`
	if err := os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelsSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := GenerateFieldsAndTables(GenOptions{
		Dir:     tmpDir,
		Tags:    "ulidstr",
		OutFile: "za_fields_tables_gen.go",
	}); err != nil {
		t.Fatalf("GenerateFieldsAndTables failed: %v", err)
	}

	outBytes, err := os.ReadFile(filepath.Join(tmpDir, "za_fields_tables_gen.go"))
	if err != nil {
		t.Fatalf("reading generated file: %v", err)
	}
	out := string(outBytes)
	for _, want := range []string{
		`func (d *Title) FieldName() string`,
		`return "title"`,
		`func (d *Qty) FieldName() string`,
		`return "qty"`,
		`func (t *Product) SelectFields() []za.Field`,
		`func (d *Product) CustomTableName() string`,
		`return "product"`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("generated output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, `func (d *ProductSummary) CustomTableName() string`) {
		t.Fatalf("unexpected CustomTableName generated for aggregate/query wrapper ProductSummary:\n%s", out)
	}
}
