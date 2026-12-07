package za

import (
	"context"
	"fmt"
	"slices"
)

// Query is a zero-method generic wrapper around *SelectBasic providing compile-time type safety
// for standalone query execution helpers (Get, First, GetByID, etc.) without generating per-model method wrappers.
type Query[T DBItemI] struct {
	S              *SelectBasic
	Tmplt          T
	fieldsFn       func(T) []Field
	afterSelect    []func([]T)
	afterSelectErr []func([]T) error
}

// NewQuery creates a new zero-method Query[T] backed by SelectBasic.
func NewQuery[T DBItemI](conn *DBConnection, tmplt T) Query[T] {
	return Query[T]{
		S:     NewSelectBasic(conn, tmplt),
		Tmplt: tmplt,
	}
}

// WithContext attaches a context.Context to Query[T] for query cancellation and timeouts.
func WithContext[T DBItemI](q Query[T], ctx context.Context) Query[T] {
	q.S.SetContext(ctx)
	return q
}

// WithFields overrides the list of selected columns using callback f on Query[T].
func WithFields[T DBItemI](q Query[T], f func(T) []Field) Query[T] {
	q.fieldsFn = f
	q.S.fieldsBasic = func(d DBItemI) []Field { return f(d.(T)) }
	return q
}

// AfterSelect registers a callback to execute after the select query completes on Query[T].
func AfterSelect[T DBItemI](q Query[T], f func([]T)) Query[T] {
	q.afterSelect = append(q.afterSelect, f)
	q.S.afterSelectBasic = append(q.S.afterSelectBasic, func(items []DBItemI) {
		typed := make([]T, len(items))
		for i, v := range items {
			typed[i] = v.(T)
		}
		f(typed)
	})
	return q
}

// AfterSelectErr registers an error-returning callback to execute after the select query completes on Query[T].
func AfterSelectErr[T DBItemI](q Query[T], f func([]T) error) Query[T] {
	q.afterSelectErr = append(q.afterSelectErr, f)
	q.S.afterSelectErr = append(q.S.afterSelectErr, func(items []DBItemI) error {
		typed := make([]T, len(items))
		for i, v := range items {
			typed[i] = v.(T)
		}
		return f(typed)
	})
	return q
}

// Preload registers zero-reflection eager loading for a foreign-key RelationField via AfterSelectErr.
// fieldFn receives each typed item and returns a pointer to its foreign-key field (e.g., func(o *Order) za.RelationField { return &o.Customer }).
func Preload[T DBItemI](q Query[T], fieldFn func(T) RelationField) Query[T] {
	return PreloadWithConn(q, q.S.DBConnection, fieldFn)
}

// PreloadWithConn registers zero-reflection eager loading for a foreign-key RelationField on a specific DBConnection via AfterSelectErr.
func PreloadWithConn[T DBItemI](q Query[T], conn *DBConnection, fieldFn func(T) RelationField) Query[T] {
	return AfterSelectErr(q, func(items []T) error {
		if len(items) == 0 {
			return nil
		}
		targetConn := conn
		if targetConn == nil {
			targetConn = q.S.DBConnection
		}
		return loadRelationTyped(targetConn, q.S.Tx, q.S.queryContext(), items, fieldFn)
	})
}

// PreloadChildren registers zero-reflection eager loading of child records via AfterSelectErr.
// childFKFn returns the child's foreign-key field referencing the parent; assignFn attaches each child to its parent.
func PreloadChildren[T DBItemI, C CanSelect[C]](q Query[T], childTmplt C, childFKFn func(C) PrimaryFieldI, assignFn func(T, C)) Query[T] {
	return PreloadChildrenWithQuery(q, childTmplt, childFKFn, assignFn, nil)
}

// PreloadChildrenWithQuery registers zero-reflection eager loading of child records with an optional child query modifier.
func PreloadChildrenWithQuery[T DBItemI, C CanSelect[C]](q Query[T], childTmplt C, childFKFn func(C) PrimaryFieldI, assignFn func(T, C), modifyQuery func(Query[C])) Query[T] {
	return AfterSelectErr(q, func(parents []T) error {
		if len(parents) == 0 {
			return nil
		}
		parentMap := make(map[PrimaryFieldType]T, len(parents))
		ids := make([]PrimaryFieldType, 0, len(parents))
		for _, p := range parents {
			id := p.GetID()
			if !PrimaryKeyIsEmpty(id) {
				if _, exists := parentMap[id]; !exists {
					parentMap[id] = p
					ids = append(ids, id)
				}
			}
		}
		if len(ids) == 0 {
			return nil
		}

		chunkSize := inChunkSize(q.S.DBConnection)
		fkField := childFKFn(childTmplt)
		for start := 0; start < len(ids); start += chunkSize {
			end := start + chunkSize
			if end > len(ids) {
				end = len(ids)
			}
			childQ := NewQuery(q.S.DBConnection, childTmplt)
			childQ.S.Tx = q.S.Tx
			childQ.S.Ctx = q.S.Ctx
			childQ.S.Limit = NoLimit
			childQ.S.AddWhere(&WhereIn[PrimaryFieldType]{
				Field:    fkField,
				Operator: IN,
				Value:    ids[start:end],
			})
			if modifyQuery != nil {
				modifyQuery(childQ)
			}
			children, err := Get(childQ)
			if err != nil {
				return err
			}
			for _, c := range children {
				if p, ok := parentMap[childFKFn(c).GetPrimaryValue()]; ok {
					assignFn(p, c)
				}
			}
		}
		return nil
	})
}

func getTyped[T DBItemI](s *SelectBasic, selI SelectI, tmplt T, fieldsFn func(T) []Field, after []func([]T), afterErr []func([]T) error, alloc func() T) ([]T, error) {
	var out []T
	if s.Limit > 0 {
		capHint := s.Limit
		if capHint > 1024 {
			capHint = 1024
		}
		out = make([]T, 0, capHint)
	}

	getFields := func(item T) []Field {
		if fieldsFn == nil {
			return GetItemFields(item)
		}
		return fieldsFn(item)
	}

	err := s.getCore(selI, tmplt, getFields(tmplt), func() (DBItemI, []Field) {
		row := alloc()
		out = append(out, row)
		return row, getFields(row)
	})
	if err != nil {
		return nil, err
	}

	var items []DBItemI
	if len(s.preloadQueries) > 0 || len(s.preload) > 0 {
		items = ItemsToBaseSlice(out)
	}

	if err := s.preloadCore(selI, items); err != nil {
		return nil, err
	}

	for _, fn := range after {
		fn(out)
	}
	for _, fn := range afterErr {
		if err := fn(out); err != nil {
			return nil, err
		}
	}

	return out, nil
}

// Get executes Query[T] and returns typed results.
func Get[T CanSelect[T]](q Query[T]) ([]T, error) {
	return getTyped(q.S, q.S, q.Tmplt, q.fieldsFn, q.afterSelect, q.afterSelectErr, func() T {
		return q.Tmplt.NewInstance()
	})
}

// Clone returns a copy of Query[T] with cloned SelectBasic and hook slices.
func Clone[T CanSelect[T]](q Query[T]) Query[T] {
	sCopy := q.S.cloneBasic()
	q.S = &sCopy
	q.afterSelect = slices.Clone(q.afterSelect)
	q.afterSelectErr = slices.Clone(q.afterSelectErr)
	return q
}

// Get2 executes Query[T] and returns typed results, logging any error to q.S.DBConnection.ErrLog().
func Get2[T CanSelect[T]](q Query[T]) []T {
	items, err := Get(q)
	if err != nil {
		q.S.DBConnection.ErrLog().Println(err)
	}
	return items
}

// Get3 executes Query[T] and returns typed results, logging any error to q.S.DBConnection.ErrLog().
//
// Deprecated: Use Get2 instead.
func Get3[T CanSelect[T]](q Query[T]) []T {
	return Get2(q)
}

// Ra2 executes Query[T] and returns typed results, logging any error at debug level.
func MustGet[T CanSelect[T]](q Query[T]) []T {
	items, err := Get(q)
	if err != nil {
		q.S.DBConnection.DebugLog().Println(err)
	}
	return items
}

// First executes Query[T] with Limit=1 and returns the single matching item or ErrNotFound if none found.
func First[T CanSelect[T]](q Query[T]) (T, error) {
	var missing T
	q.S.Limit = 1
	items, err := Get(q)
	if err != nil {
		q.S.DBConnection.ErrLog().Println(err)
		return missing, err
	}
	if len(items) == 0 {
		return missing, ErrNotFound
	}
	return items[0], nil
}

// MustFirst executes Query[T] with Limit=1 and returns the first item, logging any error at debug level.
func MustFirst[T CanSelect[T]](q Query[T]) T {
	t, err := First(q)
	if err != nil {
		q.S.DBConnection.DebugLog().Println(err)
	}
	return t
}

// GetByID fetches a single record matching primary key id on Query[T].
func GetByID[T CanSelect[T]](q Query[T], id PrimaryFieldType) (T, error) {
	item := q.Tmplt.NewInstance()
	q.S.Where(item.PrimaryField(), "=", id)
	q.S.Limit = 1
	items, err := Get(q)
	if err != nil {
		return item, err
	}
	if len(items) == 0 {
		return item, fmt.Errorf("%w: %s:%v", ErrNotFound, q.S.Table, id)
	}
	return items[0], nil
}

// ForEachBatch paginates through all matching rows in pages of size count and invokes fn with each typed slice batch.
func ForEachBatch[T CanSelect[T]](q Query[T], count int, fn func([]T)) error {
	if count > 0 {
		q.S.Limit = count
	}
	return q.S.forEachBatchCore(func() (int, error) {
		items, err := Get(q)
		if err != nil {
			return 0, err
		}
		if len(items) > 0 {
			fn(items)
		}
		return len(items), nil
	})
}

// ForEachKeyset iterates through all matching rows in O(N) using primary-key cursor pagination (WHERE pk > lastPK ORDER BY pk ASC).
func ForEachKeyset[T CanSelect[T]](q Query[T], batchSize int, fn func([]T) error) error {
	if batchSize <= 0 {
		batchSize = 100
	}
	pkField := q.Tmplt.PrimaryField()
	var lastID PrimaryFieldType
	hasLast := false

	for {
		batchQ := Clone(q)
		batchQ.S.Page = 1
		batchQ.S.Limit = batchSize
		batchQ.S.OrderClear(pkField, Ascending)
		if hasLast {
			batchQ.S.Where(pkField, Gt, lastID)
		}
		items, err := Get(batchQ)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return nil
		}
		if err := fn(items); err != nil {
			return err
		}
		if len(items) < batchSize {
			return nil
		}
		lastID = items[len(items)-1].GetID()
		hasLast = true
	}
}

// ForEach paginates through all matching rows and invokes fn on each typed item.
func ForEach[T CanSelect[T]](q Query[T], fn func(T)) error {
	return q.S.forEachBatchCore(func() (int, error) {
		items, err := Get(q)
		if err != nil {
			return 0, err
		}
		for _, v := range items {
			fn(v)
		}
		return len(items), nil
	})
}
