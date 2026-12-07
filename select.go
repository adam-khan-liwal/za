package za

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
)

// WrsrhFld represents a foreign-key field whose related record can be eagerly loaded alongside a query.
type RelationField interface {
	Field
	RelatedItemFieldI
}

// AwdwnPh pairs a Field with an OrderByType sort direction for ORDER BY clauses.
type OrderByClause struct {
	Field Field
	OrderByType
}

// OrderByType specifies SQL sort direction ("ASC" or "DESC").
type OrderByType string

// Supported SQL sort directions.
const (
	Ascending  OrderByType = "ASC"
	Descending OrderByType = "DESC"
	OrderAsc   OrderByType = Ascending
	OrderDesc  OrderByType = Descending
)

// NoLimit disables the SQL LIMIT clause on a query.
const NoLimit = -1

// TaklI2 extends TaklI with typed convenience query execution methods for model type T.
type SelectI2[T DBItemI] interface {
	SelectI
	GetBasic2() []T
	GetByIDBasic2(id PrimaryFieldType) T
	ForEachBasic2(fn func(T)) error
}

// SelectI is the non-generic query builder interface shared across Select and SelectBasic.
type SelectI interface {
	GetSelectBasic() *SelectBasic
	WhereBasic(c WhereI) SelectI
	WithBasic(...RelationField) SelectI
	WithBasicConn(RelationField, *DBConnection) SelectI
	WhereEqSadh(Field, any) SelectI
	GroupByBasic(QueryGroup)
	GetWheres() []WhereI

	ItemType() DBItemI

	GetBasic() []DBItemI
	GetByIDBasic(id PrimaryFieldType) DBItemI

	OrderBasic(Field, OrderByType)
	OrderClear(Field, OrderByType)
	FuncOnItems(fn func(DBItemI)) error
	ForEachBatchBasic(count int, fn func([]DBItemI)) error
}

// DBTwkyI2 is a marker interface with an ABC method.
type DBItemI2 interface {
	ABC()
}

// TaklTwky is a specialized Select wrapper parameterized by model, key field, and related item types.
type SelectItem[TwkyDwl any, F Field, PtrTwkyDwl interface {
	*TwkyDwl
	DBItemI

	ABC() C
}, C DBItemI, CH any] struct {
	Select[TwkyDwl, PtrTwkyDwl]
}

// CanSelect is implemented by DBItemI models that can allocate a fresh instance via Kapi_krh_tsh1.
type CanSelect[TwkyDwl DBItemI] interface {
	DBItemI
	NewInstance() TwkyDwl
}

// Select is the typed generic SQL query builder for model T and pointer type PT.
//
// Deprecated: Prefer NewQuery and Query[T] for new code.
type Select[T any, PT interface {
	*T
	DBItemI
}] struct {
	SelectBasic

	fieldsFn     func(PT) []Field
	after_select []func([]PT)
}

// SelectBasic holds the database connection, WHERE/JOIN/GROUP BY/ORDER BY clauses, pagination, context, and transaction state for a query.
type SelectBasic struct {
	DBConnection *DBConnection
	wheres       []WhereI

	ForUpdate      bool
	IsEmpty        bool
	Table          string
	Limit          int
	preload        []RelationField
	preloadQueries []PreloadQuery
	Page           int
	orderBy        []OrderByClause
	Debug          bool
	groupBy        []QueryGroup
	having         []WhereI
	Lang           string
	Tx             *sql.Tx
	Ctx            context.Context
	joins          []JoinI

	baseTmplt        DBItemI
	fieldsBasic      func(DBItemI) []Field
	afterSelectBasic []func([]DBItemI)
	afterSelectErr   []func([]DBItemI) error
}

// SetContext attaches a context.Context to SelectBasic for query cancellation and timeouts.
func (sel *SelectBasic) SetContext(ctx context.Context) {
	sel.Ctx = ctx
}

func (sel *SelectBasic) queryContext() context.Context {
	if sel.Ctx != nil {
		return sel.Ctx
	}
	return context.Background()
}

func (sel *SelectBasic) cloneBasic() SelectBasic {
	c := *sel
	c.wheres = slices.Clone(sel.wheres)
	c.preload = slices.Clone(sel.preload)
	c.preloadQueries = slices.Clone(sel.preloadQueries)
	c.orderBy = slices.Clone(sel.orderBy)
	c.groupBy = slices.Clone(sel.groupBy)
	c.having = slices.Clone(sel.having)
	c.joins = slices.Clone(sel.joins)
	c.afterSelectBasic = slices.Clone(sel.afterSelectBasic)
	c.afterSelectErr = slices.Clone(sel.afterSelectErr)
	return c
}

// TaklSadhBrkheRa returns the underlying SelectBasic struct pointer.
func (sel *SelectBasic) GetSelectBasic() *SelectBasic {
	return sel
}

// SetBrkheBasic overrides the selected columns callback on SelectBasic.
func (sel *SelectBasic) SetBrkheBasic(fn func(DBItemI) []Field) {
	sel.fieldsBasic = fn
}

// AddAfterSelectBasic registers a non-generic callback to run after select execution on SelectBasic.
func (sel *SelectBasic) AddAfterSelectBasic(fn func([]DBItemI)) {
	sel.afterSelectBasic = append(sel.afterSelectBasic, fn)
}

// ItemType returns the template item (baseTmplt) representing the queried table/model type.
func (sel *SelectBasic) ItemType() DBItemI {
	return sel.baseTmplt
}

// ChrthhSadh appends a WhereI condition to SelectBasic and returns takl as TaklI.
func (sel *SelectBasic) WhereBasic(c WhereI) SelectI {
	sel.wheres = append(sel.wheres, c)
	return sel
}

// WhereEqSadh appends an equality condition (f = a) to SelectBasic and returns takl as TaklI.
func (sel *SelectBasic) WhereEqSadh(f Field, a any) SelectI {
	sel.wheres = append(sel.wheres, Where{
		Left:  f,
		Op:    "=",
		Value: a,
	})
	return sel
}

// WrsrhSadh registers foreign-key fields to be eagerly loaded on SelectBasic and returns takl as TaklI.
func (sel *SelectBasic) WithBasic(fld ...RelationField) SelectI {
	sel.preload = append(sel.preload, fld...)
	return sel
}

// WrsrhSadh1 registers an eager foreign-key load on SelectBasic targeting a specific DBConnection mcon.
func (sel *SelectBasic) WithBasicConn(fld RelationField, conn *DBConnection) SelectI {
	sel.preloadQueries = append(sel.preloadQueries, PreloadQuery{
		Field: fld,
		Conn:  conn,
	})
	return sel
}

func (sel *SelectBasic) getBasic() ([]DBItemI, error) {
	var items []DBItemI
	if sel.Limit > 0 {
		capHint := sel.Limit
		if capHint > 1024 {
			capHint = 1024
		}
		items = make([]DBItemI, 0, capHint)
	}
	tmpl := sel.baseTmplt
	getFields := func(item DBItemI) []Field {
		if sel.fieldsBasic == nil {
			return GetItemFields(item)
		}
		return sel.fieldsBasic(item)
	}
	if err := sel.getCore(sel, tmpl, getFields(tmpl), func() (DBItemI, []Field) {
		row := NewEmpty(tmpl)
		items = append(items, row)
		return row, getFields(row)
	}); err != nil {
		return nil, err
	}
	if err := sel.preloadCore(sel, items); err != nil {
		return nil, err
	}
	for _, fn := range sel.afterSelectBasic {
		fn(items)
	}
	for _, fn := range sel.afterSelectErr {
		if err := fn(items); err != nil {
			return nil, err
		}
	}
	return items, nil
}

// GetBasic executes the query and returns the results as a slice of DBItemI.
func (sel *SelectBasic) GetBasic() []DBItemI {
	items, err := sel.getBasic()
	if err != nil {
		sel.DBConnection.ErrLog().Println(err)
	}
	return items
}

// PhIDRaSadh fetches a single record by primary key ID on SelectBasic and returns it as DBItemI (or nil on error).
func (sel *SelectBasic) GetByIDBasic(id PrimaryFieldType) DBItemI {
	sel.Where(sel.baseTmplt.PrimaryField(), "=", id)
	sel.Limit = 1
	items, err := sel.getBasic()
	if err != nil {
		sel.DBConnection.DebugLog().Println(err)
		return nil
	}
	if len(items) == 0 {
		sel.DBConnection.DebugLog().Println(sel.Table + ":" + fmt.Sprintf("%v", id) + " nshth")
		return nil
	}
	return items[0]
}

// FuncOnItems paginates through all matching rows and invokes fn on each item as a DBItemI.
func (sel *SelectBasic) FuncOnItems(fn func(DBItemI)) error {
	return sel.forEachBatchCore(func() (int, error) {
		items, err := sel.getBasic()
		if err != nil {
			return 0, err
		}
		for _, v := range items {
			fn(v)
		}
		return len(items), nil
	})
}

// ForEachBatchBasic paginates through matching rows in pages of size count and invokes fn on each batch as []DBItemI.
func (sel *SelectBasic) ForEachBatchBasic(count int, fn func([]DBItemI)) error {
	if count > 0 {
		sel.Limit = count
	}
	return sel.forEachBatchCore(func() (int, error) {
		items, err := sel.getBasic()
		if err != nil {
			return 0, err
		}
		if len(items) > 0 {
			fn(items)
		}
		return len(items), nil
	})
}

func (sel *SelectBasic) getCore(selI SelectI, tmpl DBItemI, selFields []Field, allocRow func() (DBItemI, []Field)) error {
	if sel.IsEmpty {
		return errors.New("tsh dh")
	}
	return execSelectQuery(selI, tmpl, selFields, allocRow)
}

func (sel *SelectBasic) preloadCore(selI SelectI, items []DBItemI) error {
	if len(sel.preloadQueries) > 0 || len(sel.preload) > 0 {
		return loadRelationBatch(selI, items)
	}
	return nil
}

func (sel *SelectBasic) forEachBatchCore(runPage func() (int, error)) error {
	if len(sel.orderBy) == 0 && sel.baseTmplt != nil {
		sel.OrderBy(sel.baseTmplt.PrimaryField(), Ascending)
	}
	page := 1
	for {
		sel.Page = page
		count, err := runPage()
		if err != nil {
			sel.DBConnection.ErrLog().Println("pr twlw chargy ra: ", err)
			return err
		}
		page++
		if sel.Limit <= 0 || count < sel.Limit {
			return nil
		}
	}
}

// Awdwn appends an ORDER BY field and direction to SelectBasic.
func (sel *SelectBasic) OrderBy(f Field, typ OrderByType) {
	sel.orderBy = append(sel.orderBy, OrderByClause{f, typ})
}

// OrderBasic appends an ORDER BY field and direction to SelectBasic.
func (sel *SelectBasic) OrderBasic(f Field, typ OrderByType) {
	sel.orderBy = append(sel.orderBy, OrderByClause{f, typ})
}

// OrderClear replaces any existing ORDER BY clauses with the given field and direction.
func (sel *SelectBasic) OrderClear(f Field, typ OrderByType) {
	sel.orderBy = []OrderByClause{}
	sel.orderBy = append(sel.orderBy, OrderByClause{f, typ})
}

// SmbalTx attaches an active SQL transaction to SelectBasic.
func (sel *SelectBasic) SetTx(tx *sql.Tx) {
	sel.Tx = tx
}

// WhereEq appends a table-qualified equality condition (Table.fld = s) to SelectBasic.
func (sel *SelectBasic) WhereEq(fld Field, s any) {
	sel.wheres = append(sel.wheres, WhereTable{Table: sel.Table, Where: Where{
		Left:  fld,
		Op:    "=",
		Value: s,
	}})
}

// Chrthh1 appends a custom WhereI condition to SelectBasic.
func (sel *SelectBasic) AddWhere(c WhereI) {
	sel.wheres = append(sel.wheres, c)
}

// Chrthh appends a WHERE condition (fld <o> s) to SelectBasic.
func (sel *SelectBasic) Where(fld Field, op Operator, s any) {
	sel.WhereRaw(fld, op, s)
}

// Chrthh3 appends a WHERE condition (fld <o> s) to SelectBasic.
func (sel *SelectBasic) WhereRaw(fld Field, op Operator, s any) {

	sel.wheres = append(sel.wheres, Where{
		Left:  fld,
		Op:    op,
		Value: s,
	})
}

// ChrthhTwki returns the slice of WHERE conditions attached to SelectBasic.
func (sel *SelectBasic) GetWheres() []WhereI {
	return sel.wheres
}

// GrwpSadh appends a GROUP BY specification to SelectBasic.
func (sel *SelectBasic) GroupByBasic(groupBy QueryGroup) {
	sel.GroupBy(groupBy)
}

// Grwp appends a GROUP BY specification to SelectBasic.
func (sel *SelectBasic) GroupBy(groupBy QueryGroup) {
	sel.groupBy = append(sel.groupBy, groupBy)
}

// Chelri appends a HAVING condition to SelectBasic.
func (sel *SelectBasic) Having(cond WhereI) {
	sel.having = append(sel.having, cond)
}

// Chrthh2 appends an equality WHERE condition using field c's current value.
func (sel *SelectBasic) WhereFieldEq(c Field) {
	sel.wheres = append(sel.wheres, Where{
		Left:  c,
		Op:    "=",
		Value: c.GetValue(),
	})
}

// Wrsrh registers foreign-key fields (fld) to be eagerly loaded after Select executes.
func (sel *SelectBasic) With(fld ...RelationField) {
	sel.preload = append(sel.preload, fld...)
}

// WrsrhTakl configures eager loading of a foreign-key relation field (Fld) using a target DBConnection (Mcon).
type PreloadQuery struct {
	Field   RelationField
	Conn    *DBConnection
	QueryFn func(SelectI)
}

// Takl_grwp defines a list of fields for a SQL GROUP BY clause.
type QueryGroup struct {
	Fields      []Field
	HavingCount int
}

// TrlI represents a SQL JOIN specification (INNER, LEFT, or LEFT OUTER) with join conditions, selected columns, and grouping.
type JoinI interface {
	GetTable() string
	GetWhereMany() WhereMany
	GetSelectFields(DBItemI) []Field
	GetType() JoinType
	GetGroups() []QueryGroup
}

// TrlDwl specifies the SQL JOIN type.
type JoinType int

// Supported SQL JOIN types.
const (
	INNER      JoinType = 1
	LEFT       JoinType = 2
	LEFT_OUTER JoinType = 3
)

// TrlBase holds the non-generic fields and TrlI methods shared by all Trl1[PT1] instantiations.
type JoinBase struct {
	Type      JoinType
	Table     string
	WhereMany WhereMany
	Groups    []QueryGroup
}

// Grwp_ra returns the GROUP BY specifications associated with this join.
func (joins *JoinBase) GetGroups() []QueryGroup {
	return joins.Groups
}

// TableRa returns the joined table name.
func (joins *JoinBase) GetTable() string {
	return joins.Table
}

// ChrthhDerRa returns the ON condition group for this join.
func (joins *JoinBase) GetWhereMany() WhereMany {
	return joins.WhereMany
}

// DwlRa returns the join type (INNER, LEFT, or LEFT_OUTER).
func (joins *JoinBase) GetType() JoinType {
	return joins.Type
}

// Trl1 is a generic implementation of TrlI for joining a related table onto a typed model query.
type Join1[PtrTwkyDwl1 interface {
	DBItemI
}] struct {
	JoinBase
	SelectFields func(PtrTwkyDwl1) []Field
}

// Trl describes a basic table join with join conditions and selected fields.
type Join struct {
	Table string
	WhereMany
	SelectFields func(DBItemI) []Field
}

// TaklBrkheRa returns the fields to select from the joined table for twky.
func (joins *Join1[PT1]) GetSelectFields(item DBItemI) []Field {
	if joins.SelectFields != nil {
		return joins.SelectFields(item.(PT1))
	}
	return []Field{}
}

// Clone returns a copy of the Select query builder with cloned clause slices.
func (sel *Select[T, PT]) Clone() *Select[T, PT] {
	other := *sel
	other.SelectBasic = sel.cloneBasic()
	other.after_select = slices.Clone(sel.after_select)
	return &other
}

// WrstarTable is implemented by child models that expose a single parent-linking field.
type ChildTable[TwkyDwl any] interface {
	ParentTableJoinField(TwkyDwl) Field
	DBItemI
}

// WrstarTableDer is implemented by child models that expose paired child/parent linking fields.
type ChildTableMulti[TwkyDwl any] interface {
	ParentTableJoinFields(TwkyDwl) ([]Field, []Field)
	DBItemI
}

// WrsrhWrstar represents a recursive tree of child table associations for a model.
type PreloadNode[TwkyDwl ChildTable[DBItemI]] struct {
	item     TwkyDwl
	Children []PreloadNode[TwkyDwl]
}

// BrkheC overrides the list of selected columns using callback f on Select.
func (sel *Select[T, PT]) WithFields(f func(PT) []Field) *Select[T, PT] {
	sel.fieldsFn = f
	sel.fieldsBasic = func(d DBItemI) []Field { return f(d.(PT)) }
	return sel
}

// AfterSelect registers a callback to run on the fetched result slice after Select completes.
func (sel *Select[T, PT]) AfterSelect(f func([]PT)) {
	sel.after_select = append(sel.after_select, f)
	sel.afterSelectBasic = append(sel.afterSelectBasic, func(items []DBItemI) {
		typed := make([]PT, len(items))
		for i, v := range items {
			typed[i] = v.(PT)
		}
		f(typed)
	})
}

// PrBatchChargy paginates through all matching rows in pages of size shmar and invokes fn on each non-empty slice.
func (sel *Select[TwkyDwl, PT]) ForEachBatch(count int, fn func([]PT)) error {
	sel.Limit = count
	return sel.forEachBatchCore(func() (int, error) {
		items, err := sel.Get()
		if err != nil {
			return 0, err
		}
		if len(items) > 0 {
			fn(items)
		}
		return len(items), nil
	})
}

// PrTwlwChargy paginates through all matching rows and invokes fn on each typed item.
func (sel *Select[TwkyDwl, PT]) ForEach(fn func(PT)) error {
	return sel.forEachBatchCore(func() (int, error) {
		items, err := sel.Get()
		if err != nil {
			return 0, err
		}
		for _, v := range items {
			fn(v)
		}
		return len(items), nil
	})
}

// YwRa3 executes the query with Limit=1 and returns the first item, logging any error.
func (sel *Select[TwkyDwl, PT]) MustFirst() PT {
	t, err := sel.First()
	if err != nil {
		sel.DBConnection.ErrLog().Println(err)
	}

	return t
}

// First executes the Select query with Limit=1 and returns the first matching item or ErrNotFound if none found.
func (sel *Select[TwkyDwl, PT]) First() (PT, error) {
	sel.Limit = 1
	items, err := sel.Get()
	if err != nil {
		sel.DBConnection.ErrLog().Println(err)
		return nil, err
	}

	if len(items) == 0 {
		return nil, ErrNotFound
	}

	return items[0], nil
}

// GetByID fetches a single record matching primary key id on Select.
func (sel *Select[TwkyDwl, PT]) GetByID(id PrimaryFieldType) (PT, error) {
	item := PT(new(TwkyDwl))

	sel.Limit = 1
	sel.Where(item.PrimaryField(), "=", id)
	items, err := sel.Get()
	if err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("%w: %s:%v", ErrNotFound, sel.Table, id)
	}

	return items[0], nil
}

// Get2 executes the Select query and returns the matching items, logging any error.
func (sel *Select[TwkyDwl, PT]) Get2() []PT {
	items, err := sel.Get()
	if err != nil {
		sel.DBConnection.ErrLog().Println(err)
	}

	return items
}

// Get3 executes the Select query and returns the matching items, logging any error.
//
// Deprecated: Use Get2 instead.
func (sel *Select[TwkyDwl, PT]) Get3() []PT {
	return sel.Get2()
}

// Ra executes the SELECT query, populates any joined child or parent relations, invokes AfterSelect hooks, and returns the matching records.
func (sel *Select[TwkyDwl, PT]) Get() ([]PT, error) {
	var selectedItems []PT
	if sel.Limit > 0 {
		capHint := sel.Limit
		if capHint > 1024 {
			capHint = 1024
		}
		selectedItems = make([]PT, 0, capHint)
	}

	item := PT(new(TwkyDwl))
	getFields := func(item PT) []Field {
		if sel.fieldsFn == nil {
			return GetItemFields(item)
		}
		return sel.fieldsFn(item)
	}

	err := sel.getCore(sel, item, getFields(item), func() (DBItemI, []Field) {
		row := PT(new(TwkyDwl))
		selectedItems = append(selectedItems, row)
		return row, getFields(row)
	})
	if err != nil {
		return nil, err
	}

	var items1 []DBItemI
	if len(sel.preloadQueries) > 0 || len(sel.preload) > 0 {
		items1 = ItemsToBaseSlice(selectedItems)
	}

	if err := sel.preloadCore(sel, items1); err != nil {
		return nil, err
	}

	for _, v1 := range sel.after_select {
		v1(selectedItems)
	}
	return selectedItems, nil
}
