package za_comparison

import (
	"context"
	"database/sql"
	"za"
	"strings"
	"testing"

	"go.laravel.com/model"
)

const (
	benchParentCount       = 100
	benchChildrenPerParent = 10
	benchTotalChildren     = benchParentCount * benchChildrenPerParent
)

type rawParentRow struct {
	ID       string
	SisNith  string
	SmwnNith string
	Name     string
	Category string
	Children []*rawChildRow
}

type rawChildRow struct {
	ID       string
	SisNith  string
	SmwnNith string
	Name     string
	Qty      int64
	Notes    string
	ParentID string
	Parent   *rawParentRow
}

func TestRelationComparisonSanity(t *testing.T) {
	const parentsN = 5
	const childrenPer = 4
	const totalChildren = parentsN * childrenPer

	t.Run("za", func(t *testing.T) {
		mcon := setupRelationZA(t)
		seedRelationZA(t, mcon, parentsN, childrenPer)

		// Preload belongs-to parent from children.
		childTmpl := &BenchChild{}
		qChildren := za.NewQuery(mcon, childTmpl)
		qChildren.S.Limit = totalChildren
		qChildren = za.Preload(qChildren, func(c *BenchChild) za.RelationField { return &c.ParentID })
		children, err := za.Get(qChildren)
		if err != nil {
			t.Fatalf("za preload children: %v", err)
		}
		if len(children) != totalChildren {
			t.Fatalf("expected %d children, got %d", totalChildren, len(children))
		}
		for i, c := range children {
			rel := c.ParentID.GetItem()
			if rel == nil {
				t.Fatalf("child[%d] expected preloaded parent, got nil", i)
			}
			if p, ok := rel.(*BenchParent); !ok || p.Name.Value == "" {
				t.Fatalf("child[%d] unexpected preloaded parent: %#v", i, rel)
			}
		}

		// Load sub-items (children) from parents.
		parentTmpl := &BenchParent{}
		qParents := za.NewQuery(mcon, parentTmpl)
		qParents.S.Limit = parentsN
		qParents = za.PreloadChildren(
			qParents,
			&BenchChild{},
			func(c *BenchChild) za.PrimaryFieldI { return &c.ParentID },
			func(p *BenchParent, c *BenchChild) { p.Children.AddChildItem(c) },
		)
		parents, err := za.Get(qParents)
		if err != nil {
			t.Fatalf("za preload sub items: %v", err)
		}
		if len(parents) != parentsN {
			t.Fatalf("expected %d parents, got %d", parentsN, len(parents))
		}
		for i, p := range parents {
			if len(p.Children.ChildItems) != childrenPer {
				t.Fatalf("parent[%d] expected %d children, got %d", i, childrenPer, len(p.Children.ChildItems))
			}
		}
	})

	t.Run("gorm", func(t *testing.T) {
		db := setupRelationGORM(t)
		seedRelationGORM(t, db, parentsN, childrenPer)

		var children []GormChild
		if err := db.Preload("Parent").Limit(totalChildren).Find(&children).Error; err != nil {
			t.Fatalf("gorm preload children: %v", err)
		}
		if len(children) != totalChildren {
			t.Fatalf("expected %d children, got %d", totalChildren, len(children))
		}
		for i, c := range children {
			if c.Parent == nil || c.Parent.Name == "" {
				t.Fatalf("child[%d] expected preloaded parent, got %#v", i, c.Parent)
			}
		}

		var parents []GormParent
		if err := db.Preload("Children").Limit(parentsN).Find(&parents).Error; err != nil {
			t.Fatalf("gorm preload sub items: %v", err)
		}
		if len(parents) != parentsN {
			t.Fatalf("expected %d parents, got %d", parentsN, len(parents))
		}
		for i, p := range parents {
			if len(p.Children) != childrenPer {
				t.Fatalf("parent[%d] expected %d children, got %d", i, childrenPer, len(p.Children))
			}
		}
	})

	t.Run("ent", func(t *testing.T) {
		client := setupENT(t)
		seedRelationENT(t, client, parentsN, childrenPer)
		ctx := context.Background()

		children, err := client.Child.Query().WithParent().Limit(totalChildren).All(ctx)
		if err != nil {
			t.Fatalf("ent preload children: %v", err)
		}
		if len(children) != totalChildren {
			t.Fatalf("expected %d children, got %d", totalChildren, len(children))
		}
		for i, c := range children {
			if c.Edges.Parent == nil || c.Edges.Parent.Name == "" {
				t.Fatalf("child[%d] expected preloaded parent, got %#v", i, c.Edges.Parent)
			}
		}

		parents, err := client.Parent.Query().WithChildren().Limit(parentsN).All(ctx)
		if err != nil {
			t.Fatalf("ent preload sub items: %v", err)
		}
		if len(parents) != parentsN {
			t.Fatalf("expected %d parents, got %d", parentsN, len(parents))
		}
		for i, p := range parents {
			if len(p.Edges.Children) != childrenPer {
				t.Fatalf("parent[%d] expected %d children, got %d", i, childrenPer, len(p.Edges.Children))
			}
		}
	})

	t.Run("laravel", func(t *testing.T) {
		ctx := setupRelationLaravel(t)
		seedRelationLaravel(t, ctx, parentsN, childrenPer)

		children, err := model.Query[LaravelChild]().With("parent").Limit(totalChildren).Get(ctx)
		if err != nil {
			t.Fatalf("laravel preload children: %v", err)
		}
		if len(children) != totalChildren {
			t.Fatalf("expected %d children, got %d", totalChildren, len(children))
		}
		for i, c := range children {
			if c.Parent == nil || c.Parent.Name == "" {
				t.Fatalf("child[%d] expected preloaded parent, got %#v", i, c.Parent)
			}
		}

		parents, err := model.Query[LaravelParent]().With("children").Limit(parentsN).Get(ctx)
		if err != nil {
			t.Fatalf("laravel preload sub items: %v", err)
		}
		if len(parents) != parentsN {
			t.Fatalf("expected %d parents, got %d", parentsN, len(parents))
		}
		for i, p := range parents {
			if len(p.Children) != childrenPer {
				t.Fatalf("parent[%d] expected %d children, got %d", i, childrenPer, len(p.Children))
			}
		}
	})
}

// BenchmarkPreload benchmarks loading 1000 child rows while preloading their 100 parent rows.
func BenchmarkPreload(b *testing.B) {
	b.Run("za", func(b *testing.B) {
		mcon := setupRelationZA(b)
		seedRelationZA(b, mcon, benchParentCount, benchChildrenPerParent)
		tmplt := &BenchChild{}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			q := za.NewQuery(mcon, tmplt)
			q.S.Limit = benchTotalChildren
			q = za.Preload(q, func(c *BenchChild) za.RelationField { return &c.ParentID })
			children, err := za.Get(q)
			if err != nil {
				b.Fatal(err)
			}
			if len(children) != benchTotalChildren {
				b.Fatalf("expected %d children, got %d", benchTotalChildren, len(children))
			}
		}
	})

	b.Run("gorm", func(b *testing.B) {
		db := setupRelationGORM(b)
		seedRelationGORM(b, db, benchParentCount, benchChildrenPerParent)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var children []GormChild
			if err := db.Preload("Parent").Limit(benchTotalChildren).Find(&children).Error; err != nil {
				b.Fatal(err)
			}
			if len(children) != benchTotalChildren {
				b.Fatalf("expected %d children, got %d", benchTotalChildren, len(children))
			}
		}
	})

	b.Run("ent", func(b *testing.B) {
		client := setupENT(b)
		seedRelationENT(b, client, benchParentCount, benchChildrenPerParent)
		ctx := context.Background()

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			children, err := client.Child.Query().WithParent().Limit(benchTotalChildren).All(ctx)
			if err != nil {
				b.Fatal(err)
			}
			if len(children) != benchTotalChildren {
				b.Fatalf("expected %d children, got %d", benchTotalChildren, len(children))
			}
		}
	})

	b.Run("laravel", func(b *testing.B) {
		ctx := setupRelationLaravel(b)
		seedRelationLaravel(b, ctx, benchParentCount, benchChildrenPerParent)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			children, err := model.Query[LaravelChild]().With("parent").Limit(benchTotalChildren).Get(ctx)
			if err != nil {
				b.Fatal(err)
			}
			if len(children) != benchTotalChildren {
				b.Fatalf("expected %d children, got %d", benchTotalChildren, len(children))
			}
		}
	})

	b.Run("raw_sql", func(b *testing.B) {
		mcon := setupRelationZA(b)
		seedRelationZA(b, mcon, benchParentCount, benchChildrenPerParent)
		db := mcon.SQLDB

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rows, err := db.Query("SELECT gana, sis_nith, smwn_nith, name, qty, notes, parent_id FROM bench_child LIMIT ?", benchTotalChildren)
			if err != nil {
				b.Fatal(err)
			}
			children := make([]rawChildRow, 0, benchTotalChildren)
			seen := make(map[string]struct{}, benchParentCount)
			parentIDs := make([]any, 0, benchParentCount)
			for rows.Next() {
				var c rawChildRow
				if err := rows.Scan(&c.ID, &c.SisNith, &c.SmwnNith, &c.Name, &c.Qty, &c.Notes, &c.ParentID); err != nil {
					_ = rows.Close()
					b.Fatal(err)
				}
				if c.ParentID != "" {
					if _, ok := seen[c.ParentID]; !ok {
						seen[c.ParentID] = struct{}{}
						parentIDs = append(parentIDs, c.ParentID)
					}
				}
				children = append(children, c)
			}
			if err := rows.Err(); err != nil {
				_ = rows.Close()
				b.Fatal(err)
			}
			_ = rows.Close()

			if len(parentIDs) > 0 {
				placeholders := strings.Repeat("?,", len(parentIDs))
				placeholders = placeholders[:len(placeholders)-1]
				pRows, err := db.Query("SELECT gana, sis_nith, smwn_nith, name, category FROM bench_parent WHERE gana IN ("+placeholders+")", parentIDs...)
				if err != nil {
					b.Fatal(err)
				}
				parentMap := make(map[string]*rawParentRow, len(parentIDs))
				for pRows.Next() {
					p := &rawParentRow{}
					if err := pRows.Scan(&p.ID, &p.SisNith, &p.SmwnNith, &p.Name, &p.Category); err != nil {
						_ = pRows.Close()
						b.Fatal(err)
					}
					parentMap[p.ID] = p
				}
				if err := pRows.Err(); err != nil {
					_ = pRows.Close()
					b.Fatal(err)
				}
				_ = pRows.Close()

				for idx := range children {
					if p, ok := parentMap[children[idx].ParentID]; ok {
						children[idx].Parent = p
					}
				}
			}

			if len(children) != benchTotalChildren {
				b.Fatalf("expected %d children, got %d", benchTotalChildren, len(children))
			}
		}
	})
}

// BenchmarkLoadSubItems benchmarks loading 100 parent rows along with their 1000 child sub-items.
func BenchmarkLoadSubItems(b *testing.B) {
	b.Run("za", func(b *testing.B) {
		mcon := setupRelationZA(b)
		seedRelationZA(b, mcon, benchParentCount, benchChildrenPerParent)
		tmplt := &BenchParent{}
		childTmpl := &BenchChild{}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			q := za.NewQuery(mcon, tmplt)
			q.S.Limit = benchParentCount
			q = za.PreloadChildren(
				q,
				childTmpl,
				func(c *BenchChild) za.PrimaryFieldI { return &c.ParentID },
				func(p *BenchParent, c *BenchChild) { p.Children.AddChildItem(c) },
			)
			parents, err := za.Get(q)
			if err != nil {
				b.Fatal(err)
			}
			if len(parents) != benchParentCount {
				b.Fatalf("expected %d parents, got %d", benchParentCount, len(parents))
			}
		}
	})

	b.Run("gorm", func(b *testing.B) {
		db := setupRelationGORM(b)
		seedRelationGORM(b, db, benchParentCount, benchChildrenPerParent)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			var parents []GormParent
			if err := db.Preload("Children").Limit(benchParentCount).Find(&parents).Error; err != nil {
				b.Fatal(err)
			}
			if len(parents) != benchParentCount {
				b.Fatalf("expected %d parents, got %d", benchParentCount, len(parents))
			}
		}
	})

	b.Run("ent", func(b *testing.B) {
		client := setupENT(b)
		seedRelationENT(b, client, benchParentCount, benchChildrenPerParent)
		ctx := context.Background()

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			parents, err := client.Parent.Query().WithChildren().Limit(benchParentCount).All(ctx)
			if err != nil {
				b.Fatal(err)
			}
			if len(parents) != benchParentCount {
				b.Fatalf("expected %d parents, got %d", benchParentCount, len(parents))
			}
		}
	})

	b.Run("laravel", func(b *testing.B) {
		ctx := setupRelationLaravel(b)
		seedRelationLaravel(b, ctx, benchParentCount, benchChildrenPerParent)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			parents, err := model.Query[LaravelParent]().With("children").Limit(benchParentCount).Get(ctx)
			if err != nil {
				b.Fatal(err)
			}
			if len(parents) != benchParentCount {
				b.Fatalf("expected %d parents, got %d", benchParentCount, len(parents))
			}
		}
	})

	b.Run("raw_sql", func(b *testing.B) {
		mcon := setupRelationZA(b)
		seedRelationZA(b, mcon, benchParentCount, benchChildrenPerParent)
		db := mcon.SQLDB

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			parents, err := loadRawParentsWithChildren(db, benchParentCount)
			if err != nil {
				b.Fatal(err)
			}
			if len(parents) != benchParentCount {
				b.Fatalf("expected %d parents, got %d", benchParentCount, len(parents))
			}
		}
	})
}

func loadRawParentsWithChildren(db *sql.DB, limit int) ([]*rawParentRow, error) {
	rows, err := db.Query("SELECT gana, sis_nith, smwn_nith, name, category FROM bench_parent LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	parents := make([]*rawParentRow, 0, limit)
	parentMap := make(map[string]*rawParentRow, limit)
	parentIDs := make([]any, 0, limit)
	for rows.Next() {
		p := &rawParentRow{}
		if err := rows.Scan(&p.ID, &p.SisNith, &p.SmwnNith, &p.Name, &p.Category); err != nil {
			_ = rows.Close()
			return nil, err
		}
		parents = append(parents, p)
		parentMap[p.ID] = p
		parentIDs = append(parentIDs, p.ID)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()

	if len(parentIDs) > 0 {
		placeholders := strings.Repeat("?,", len(parentIDs))
		placeholders = placeholders[:len(placeholders)-1]
		cRows, err := db.Query("SELECT gana, sis_nith, smwn_nith, name, qty, notes, parent_id FROM bench_child WHERE parent_id IN ("+placeholders+")", parentIDs...)
		if err != nil {
			return nil, err
		}
		for cRows.Next() {
			c := &rawChildRow{}
			if err := cRows.Scan(&c.ID, &c.SisNith, &c.SmwnNith, &c.Name, &c.Qty, &c.Notes, &c.ParentID); err != nil {
				_ = cRows.Close()
				return nil, err
			}
			if p, ok := parentMap[c.ParentID]; ok {
				p.Children = append(p.Children, c)
			}
		}
		if err := cRows.Err(); err != nil {
			_ = cRows.Close()
			return nil, err
		}
		_ = cRows.Close()
	}

	return parents, nil
}
