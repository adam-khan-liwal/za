package za_test

import (
	"errors"
	"za"
	"strings"
	"testing"
)

func TestForeignKeyItemField_EmptyItem(t *testing.T) {
	var fk za.ForeignKeyItemField[*testParent]

	empty1 := fk.EmptyItem()
	if empty1 == nil {
		t.Fatal("EmptyItem() returned nil")
	}
	p1, ok := empty1.(*testParent)
	if !ok {
		t.Fatalf("EmptyItem() returned %T, want *testParent", empty1)
	}
	if got := za.TableName(empty1); got != "test_parent" {
		t.Fatalf("TableName(EmptyItem()) = %q, want %q", got, "test_parent")
	}

	empty2 := fk.EmptyItem()
	p2, ok := empty2.(*testParent)
	if !ok {
		t.Fatalf("second EmptyItem() returned %T, want *testParent", empty2)
	}
	if p1 == p2 {
		t.Fatal("EmptyItem() returned the same pointer twice; expected fresh allocations")
	}
}

func TestForeignKeyItemField_SetAndGetItem(t *testing.T) {
	var fk za.ForeignKeyItemField[*testParent]

	if got := fk.GetItem(); got != nil {
		t.Fatalf("initial GetItem() = %v, want nil", got)
	}

	parent := &testParent{}
	parent.Title.Value = "Cached Parent"
	fk.SetItem(parent)

	if got := fk.GetItem(); got != parent {
		t.Fatalf("GetItem() = %v, want %v", got, parent)
	}

	// Assigning a mismatched DBItemI type must panic.
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic when calling SetItem with wrong DBItemI type")
		}
		msg, ok := r.(string)
		if !ok || !strings.Contains(msg, "test_parent") || !strings.Contains(msg, "adm_azmeshti_Table") {
			t.Fatalf("unexpected panic message: %v", r)
		}
	}()
	fk.SetItem(&testAdmItem{})
}

func TestForeignKeyItemField_GetRelatedItem_ErrorsAndCaching(t *testing.T) {
	conn := setupTestItems(t)

	// 1. Empty primary key returns error and nil.
	var emptyFK testParentFKFld
	got, err := emptyFK.GetRelatedItem(conn)
	if err == nil || got != nil {
		t.Fatalf("empty FK GetRelatedItem() = (%v, %v), want (nil, error)", got, err)
	}
	if gotMust := za.MustGetRelatedItem(&emptyFK, conn); gotMust != nil {
		t.Fatalf("empty FK MustGetRelatedItem() = %v, want nil", gotMust)
	}

	// 2. Insert a parent, then delete it to obtain a valid non-zero missing ID.
	ghost := &testParent{}
	ghost.Title.Value = "Ghost"
	if err := za.InsertFull(conn, ghost); err != nil {
		t.Fatal(err)
	}
	missingID := ghost.GetID()
	if err := za.Delete(ghost); err != nil {
		t.Fatal(err)
	}

	var missingFK testParentFKFld
	missingFK.Value = missingID
	got, err = missingFK.GetRelatedItem(conn)
	if !errors.Is(err, za.ErrNotFound) || got != nil {
		t.Fatalf("missing FK GetRelatedItem() = (%v, %v), want (nil, ErrNotFound)", got, err)
	}
	if gotMust := za.MustGetRelatedItem(&missingFK, conn); gotMust != nil {
		t.Fatalf("missing FK MustGetRelatedItem() = %v, want nil", gotMust)
	}

	// 3. Valid primary key lazily loads and caches the related item.
	parent := &testParent{}
	parent.Title.Value = "Original Title"
	if err := za.InsertFull(conn, parent); err != nil {
		t.Fatal(err)
	}

	var fk testParentFKFld
	fk.Value = parent.GetID()
	loaded, err := fk.GetRelatedItem(conn)
	if err != nil {
		t.Fatalf("GetRelatedItem() unexpected error: %v", err)
	}
	if loaded == nil || loaded.GetID() != parent.GetID() || loaded.Title.Value != "Original Title" {
		t.Fatalf("GetRelatedItem() = %+v, want ID=%v Title=%q", loaded, parent.GetID(), "Original Title")
	}
	if fk.GetItem() != loaded {
		t.Fatalf("expected loaded item to be cached in GetItem()")
	}

	// Update DB row; subsequent GetRelatedItem should return the cached pointer.
	parent.Title.Value = "Updated Title"
	if err := za.Update(parent, &parent.Title); err != nil {
		t.Fatal(err)
	}
	cached, err := fk.GetRelatedItem(conn)
	if err != nil {
		t.Fatalf("cached GetRelatedItem() unexpected error: %v", err)
	}
	if cached != loaded || cached.Title.Value != "Original Title" {
		t.Fatalf("expected cached pointer with Original Title, got %+v", cached)
	}

	// MustGetRelatedItem and LoadRelatedItem on a fresh FK load the updated row.
	var fk2 testParentFKFld
	fk2.Value = parent.GetID()
	mustLoaded := za.MustGetRelatedItem(&fk2, conn)
	if mustLoaded == nil || mustLoaded.Title.Value != "Updated Title" {
		t.Fatalf("MustGetRelatedItem() = %+v, want Updated Title", mustLoaded)
	}

	var fk3 testParentFKFld
	fk3.Value = parent.GetID()
	raw := za.LoadRelatedItem(&fk3, conn)
	rawParent, ok := raw.(*testParent)
	if !ok || rawParent.Title.Value != "Updated Title" {
		t.Fatalf("LoadRelatedItem() = %T (%+v), want *testParent with Updated Title", raw, raw)
	}
}

func TestForeignKeyItemField_GetRelatedItemTx(t *testing.T) {
	conn := setupTestItems(t)

	tx, err := conn.SQLDB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()

	parent := &testParent{}
	parent.Title.Value = "Tx Parent"
	if err := za.InsertFullTx(conn, parent, tx); err != nil {
		t.Fatal(err)
	}

	// Empty FK in tx returns error and nil.
	var emptyFK testParentFKFld
	if got, err := za.GetRelatedItemTx(&emptyFK.ForeignKeyItemField, conn, tx); err == nil || got != nil {
		t.Fatalf("empty FK GetRelatedItemTx() = (%v, %v), want (nil, error)", got, err)
	}
	if got := za.MustGetRelatedItemTx(&emptyFK.ForeignKeyItemField, conn, tx); got != nil {
		t.Fatalf("empty FK MustGetRelatedItemTx() = %v, want nil", got)
	}

	// Valid FK sees uncommitted row inside tx.
	var fk testParentFKFld
	fk.Value = parent.GetID()
	got, err := za.GetRelatedItemTx(&fk.ForeignKeyItemField, conn, tx)
	if err != nil {
		t.Fatalf("GetRelatedItemTx() unexpected error: %v", err)
	}
	if got == nil || got.GetID() != parent.GetID() || got.Title.Value != "Tx Parent" {
		t.Fatalf("GetRelatedItemTx() = %+v, want Tx Parent", got)
	}

	var fkMust testParentFKFld
	fkMust.Value = parent.GetID()
	gotMust := za.MustGetRelatedItemTx(&fkMust.ForeignKeyItemField, conn, tx)
	if gotMust == nil || gotMust.Title.Value != "Tx Parent" {
		t.Fatalf("MustGetRelatedItemTx() = %+v, want Tx Parent", gotMust)
	}
}

func TestForeignKeyItemField_PreloadAndLoadRelation(t *testing.T) {
	conn := setupTestItems(t)

	p1 := &testParent{}
	p1.Title.Value = "Alpha"
	if err := za.InsertFull(conn, p1); err != nil {
		t.Fatal(err)
	}

	c1 := &testItem{}
	c1.Title.Value = "Item 1"
	c1.ParentID.Value = p1.GetID()
	if err := za.InsertFull(conn, c1); err != nil {
		t.Fatal(err)
	}

	c2 := &testItem{}
	c2.Title.Value = "Item 2"
	c2.ParentID.Value = p1.GetID()
	if err := za.InsertFull(conn, c2); err != nil {
		t.Fatal(err)
	}

	cOrphan := &testItem{}
	cOrphan.Title.Value = "Item 3 Orphan"
	if err := za.InsertFull(conn, cOrphan); err != nil {
		t.Fatal(err)
	}

	// Typed Preload via za.Preload
	tmpl := &testItem{}
	q := za.NewQuery(conn, tmpl)
	q = za.Preload(q, func(it *testItem) za.RelationField { return &it.ParentID })
	q.S.OrderBy(&tmpl.Title, za.Ascending)

	items, err := za.Get(q)
	if err != nil {
		t.Fatalf("Preload query failed: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
	for i := 0; i < 2; i++ {
		rel := items[i].ParentID.GetItem()
		if rel == nil || rel.(*testParent).Title.Value != "Alpha" {
			t.Fatalf("item[%d] expected preloaded Alpha, got %v", i, rel)
		}
	}
	if rel := items[2].ParentID.GetItem(); rel != nil {
		t.Fatalf("orphan item expected nil preloaded parent, got %v", rel)
	}

	// Direct LoadRelation
	fresh1 := &testItem{}
	fresh1.ParentID.Value = p1.GetID()
	freshOrphan := &testItem{}
	if err := za.LoadRelation(conn, []za.DBItemI{fresh1, freshOrphan}, &tmpl.ParentID, nil); err != nil {
		t.Fatalf("LoadRelation failed: %v", err)
	}
	if rel := fresh1.ParentID.GetItem(); rel == nil || rel.(*testParent).Title.Value != "Alpha" {
		t.Fatalf("LoadRelation fresh1 expected Alpha, got %v", rel)
	}
	if rel := freshOrphan.ParentID.GetItem(); rel != nil {
		t.Fatalf("LoadRelation freshOrphan expected nil, got %v", rel)
	}
}
