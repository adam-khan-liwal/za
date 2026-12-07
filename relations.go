package za

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
)

func inChunkSize(conn *DBConnection) int {
	if conn != nil && conn.IsSQLite {
		return 500
	}
	return 5000
}

var (
	tableNameCache sync.Map // map[reflect.Type]string
	fieldNameCache sync.Map // map[reflect.Type]string
)

// DBTwkyArrWarwh2 converts a typed slice of DBItemI-implementing items into []DBItemI.
func ItemsToBaseSlice[A DBItemI](items []A) []DBItemI {
	baseItems := make([]DBItemI, len(items))
	for i, v := range items {
		baseItems[i] = v
	}

	return baseItems
}

// DBTwkyArrWarwh converts a typed slice of model pointers into []DBItemI.
func TypedItemsToBaseSlice[A any, AP interface {
	*A
	DBItemI
}](items []AP) []DBItemI {
	baseItems := make([]DBItemI, len(items))
	for i, v := range items {
		baseItems[i] = v
	}

	return baseItems
}

// Wrsrh_twki_smbal eagerly loads the foreign-key relation fld for all items in taklshwi_twki.
func LoadRelationItems[A any, AP interface {
	*A
	DBItemI
}](conn *DBConnection, selectedItems []AP, fld RelationField) error {
	if len(selectedItems) == 0 {
		return nil
	}

	baseSelectedItems := TypedItemsToBaseSlice(selectedItems)
	err := LoadRelation(conn, baseSelectedItems, fld, nil)
	if err != nil {
		return err
	}

	return nil
}

// loadRelationTyped eagerly loads a foreign-key relation for typed items without reflection.
func loadRelationTyped[T DBItemI](conn *DBConnection, tx *sql.Tx, ctx context.Context, items []T, fieldFn func(T) RelationField) error {
	if len(items) == 0 {
		return nil
	}

	flds := make([]RelationField, len(items))
	seen := make(map[PrimaryFieldType]struct{}, len(items))
	ids := make([]PrimaryFieldType, 0, len(items))

	for i, item := range items {
		fld := fieldFn(item)
		flds[i] = fld
		id := fld.GetPrimaryValue()
		if !PrimaryKeyIsEmpty(id) {
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				ids = append(ids, id)
			}
		}
	}

	if len(ids) == 0 {
		return nil
	}

	return fetchAndAssignRelations(conn, tx, ctx, flds, ids)
}

func fetchAndAssignRelations(conn *DBConnection, tx *sql.Tx, ctx context.Context, flds []RelationField, ids []PrimaryFieldType) error {
	otherItem := flds[0].EmptyItem()
	byID := make(map[PrimaryFieldType]DBItemI, len(ids))

	chunkSize := inChunkSize(conn)
	for start := 0; start < len(ids); start += chunkSize {
		end := start + chunkSize
		if end > len(ids) {
			end = len(ids)
		}
		q := NewSelectBasic(conn, otherItem)
		base := q.GetSelectBasic()
		base.Tx = tx
		base.Ctx = ctx
		base.Limit = NoLimit
		q.WhereBasic(&WhereIn[PrimaryFieldType]{
			Field:    otherItem.PrimaryField(),
			Operator: IN,
			Value:    ids[start:end],
		})
		fetched, err := base.getBasic()
		if err != nil {
			return err
		}
		for _, c := range fetched {
			byID[c.GetID()] = c
		}
	}

	for _, fld := range flds {
		if c, ok := byID[fld.GetPrimaryValue()]; ok {
			fld.SetItem(c)
		}
	}
	return nil
}

// loadRelationBatch executes all registered eager foreign-key relation loads for selectedItems.
func loadRelationBatch(sel SelectI, selectedItems []DBItemI) error {
	if len(selectedItems) == 0 {
		return nil
	}
	base := sel.GetSelectBasic()

	for _, v := range base.preloadQueries {
		if err := loadRelationReflect(v.Conn, base.Tx, base.queryContext(), selectedItems, v.Field, v.QueryFn); err != nil {
			return err
		}
	}

	for _, v := range base.preload {
		if err := loadRelationReflect(base.DBConnection, base.Tx, base.queryContext(), selectedItems, v, nil); err != nil {
			return err
		}
	}

	return nil
}

func loadRelationReflect(conn *DBConnection, tx *sql.Tx, ctx context.Context, selectedItems []DBItemI, tmplFld RelationField, queryFn func(SelectI)) error {
	if len(selectedItems) == 0 {
		return nil
	}
	flds := make([]RelationField, len(selectedItems))
	seen := make(map[PrimaryFieldType]struct{}, len(selectedItems))
	ids := make([]PrimaryFieldType, 0, len(selectedItems))

	for i, selectedItem := range selectedItems {
		fld := GetRelationField(selectedItem, tmplFld)
		flds[i] = fld
		if fld == nil {
			continue
		}
		id := fld.GetPrimaryValue()
		if !PrimaryKeyIsEmpty(id) {
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				ids = append(ids, id)
			}
		}
	}

	if len(ids) == 0 {
		return nil
	}

	otherItem := tmplFld.EmptyItem()
	byID := make(map[PrimaryFieldType]DBItemI, len(ids))

	chunkSize := inChunkSize(conn)
	for start := 0; start < len(ids); start += chunkSize {
		end := start + chunkSize
		if end > len(ids) {
			end = len(ids)
		}
		q := NewSelectBasic(conn, otherItem)
		base := q.GetSelectBasic()
		base.Tx = tx
		base.Ctx = ctx
		base.Limit = NoLimit
		q.WhereBasic(&WhereIn[PrimaryFieldType]{
			Field:    otherItem.PrimaryField(),
			Operator: IN,
			Value:    ids[start:end],
		})
		if queryFn != nil {
			queryFn(q)
		}
		fetched, err := base.getBasic()
		if err != nil {
			return err
		}
		for _, c := range fetched {
			byID[c.GetID()] = c
		}
	}

	for _, fld := range flds {
		if fld == nil {
			continue
		}
		if c, ok := byID[fld.GetPrimaryValue()]; ok {
			fld.SetItem(c)
		}
	}

	return nil
}

// LoadRelation batch-fetches referenced items for foreign-key field fld across selectedItems and assigns them via SetItem.
func LoadRelation(conn *DBConnection, selectedItems []DBItemI, fld RelationField, tx *sql.Tx) error {
	return loadRelationReflect(conn, tx, context.Background(), selectedItems, fld, nil)
}

// TableName returns the SQL table name for model f, using HasCustomTableName if implemented or falling back to cached lowercase struct reflection.
func TableName(f DBItemI) string {
	if s, ok := f.(HasCustomTableName); ok {
		if tableName := s.CustomTableName(); tableName != "" {
			return tableName
		}
	}

	t := reflect.TypeOf(f)
	if cached, ok := tableNameCache.Load(t); ok {
		return cached.(string)
	}
	tableName := strings.ToLower(t.Elem().Name())
	tableNameCache.Store(t, tableName)
	return tableName
}

// BlTableNwmLri is implemented by models that specify their SQL table name explicitly without reflection.
type HasCustomTableName interface {
	CustomTableName() string
}

// BlTwkyI is the interface implemented by foreign-key fields (BlTwky) that can resolve, cache, and assign a referenced DBItemI.
type RelatedItemFieldI interface {
	PrimaryFieldI
	SetItem(DBItemI)
	Field
	GetItem() DBItemI
	EmptyItem() DBItemI
}

// fkItemBase holds the non-generic foreign-key state so Twky() is not stenciled per model type.
type fkItemBase struct {
	ForeignKeyField
	item DBItemI
}

// Twky returns the already-cached related item as DBItemI without querying the database.
func (t *fkItemBase) GetItem() DBItemI {
	return t.item
}

// fkLoadByPK lazily loads the referenced item for f within tx (if not already cached) using non-generic TaklI.
func fkLoadByPK(conn *DBConnection, tx *sql.Tx, f RelatedItemFieldI) (DBItemI, error) {
	if cached := f.GetItem(); cached != nil {
		return cached, nil
	}
	id := f.GetPrimaryValue()
	if PrimaryKeyIsEmpty(id) {
		return nil, errors.New("ID zero dh")
	}
	otherItem := f.EmptyItem()
	sel := NewSelectBasic(conn, otherItem)
	sel.GetSelectBasic().Tx = tx
	res := sel.GetByIDBasic(id)
	if res == nil {
		return nil, ErrNotFound
	}
	f.SetItem(res)
	return res, nil
}

// TwkyRa1 returns the referenced item for f as DBItemI (lazy-loading from mcon if needed), or nil if unavailable.
func LoadRelatedItem(f RelatedItemFieldI, conn *DBConnection) DBItemI {
	res, _ := fkLoadByPK(conn, nil, f)
	return res
}

// TwkyRaTx returns the referenced item for t, lazily querying mcon within tx by primary key if needed.
func GetRelatedItemTx[PT DBItemI](t *ForeignKeyItemField[PT], conn *DBConnection, tx *sql.Tx) (PT, error) {
	res, err := fkLoadByPK(conn, tx, t)
	if err != nil {
		var zero PT
		return zero, err
	}
	return res.(PT), nil
}

// TwkyRa2Tx returns the referenced item for t (lazy-loading from mcon within tx if needed), ignoring any error.
func MustGetRelatedItemTx[PT DBItemI](t *ForeignKeyItemField[PT], conn *DBConnection, tx *sql.Tx) PT {
	item, _ := GetRelatedItemTx(t, conn, tx)
	return item
}

// ForeignKeyItemField represents a foreign-key column referencing a related model of pointer type PT, with support for lazy loading and eager caching.
type ForeignKeyItemField[PT DBItemI] struct {
	fkItemBase
}

// TwkySmbal assigns the cached related item twky, panicking if twky does not match type PT.
func (t *ForeignKeyItemField[PT]) SetItem(item DBItemI) {
	switch s := item.(type) {
	case PT:
		t.item = s
	default:
		panic("bl twky sm ndh " + TableName(t.EmptyItem()) + " got:" + TableName(item))
	}
}

// MustGetRelatedItem returns the referenced item (lazy-loading from conn if needed), ignoring any error.
func MustGetRelatedItem[PT any](t interface {
	GetRelatedItem(*DBConnection) (PT, error)
}, conn *DBConnection) PT {
	item, _ := t.GetRelatedItem(conn)
	return item
}

// TshTwky allocates and returns an empty instance of the referenced model type PT as DBItemI.
func (t *ForeignKeyItemField[PT]) EmptyItem() DBItemI {
	return reflect.New(reflect.TypeFor[PT]().Elem()).Interface().(DBItemI)
}

// TwkyRa returns the referenced item, lazily querying mcon by primary key if it has not been loaded yet.
func (t *ForeignKeyItemField[PT]) GetRelatedItem(conn *DBConnection) (PT, error) {
	res, err := fkLoadByPK(conn, nil, t)
	if err != nil {
		var zero PT
		return zero, err
	}
	return res.(PT), nil
}

// PrimaryField represents a table's primary key field wrapping ForeignKeyField.
type PrimaryField struct {
	ForeignKeyField
}

// IsPrimaryField reports that PrimaryField is a primary key field.
func (f *PrimaryField) IsPrimaryField() bool { return true }

// LwmrnyFldI is implemented by primary and foreign key fields that can get and set PrimaryFieldType values.
type PrimaryFieldI interface {
	ForeignKeyFieldI
	SetValue(PrimaryFieldType)
	GetPrimaryValue() PrimaryFieldType
}

// WrstarTwkiFldI is an interface for fields holding a collection of child records (wrstar).
type ChildItemsFieldI interface {
	SetItem(DBItemI)
	ItemsQuery(conn *DBConnection, ids []IntFieldI) SelectI
	ParentIDField(DBItemI) IntFieldI
}

// PlarTwkyFld is implemented by foreign-key fields referencing a typed parent model PT.
type ParentItemField[PT DBItemI] interface {
	RelatedItemFieldI
	GetRelatedItem(conn *DBConnection) (PT, error)
}

// WrstarTableYwFld is implemented by child models that expose their parent foreign-key field via Plar_twky_fld_ra.
type ChildTableSingleField[TDP DBItemI] interface {
	DBItemI
	ChildItemI
	GetParentItemField() ParentItemField[TDP]
}

type parentTableJoin struct {
	tableJoinBase
	item    DBItemI
	joinFld PrimaryFieldI
}

func (p *parentTableJoin) GetJoinField() PrimaryFieldI { return p.joinFld }
func (p *parentTableJoin) GetItem() DBItemI            { return p.item }
func (p *parentTableJoin) ChildrenQuery(item DBItemI, conn *DBConnection) SelectI {
	return tableJoinQuery(p.item, p.joinFld, item.GetID(), conn)
}
func (p *parentTableJoin) ChildrenQueryMulti(conn *DBConnection, items []DBItemI) SelectI {
	return tableJoinQueryMulti(p.item, p.joinFld, items, conn)
}

// Table_traw_plar_twky_jwrkrh constructs a TableJoinI linking child model WDP to parent model TDP via Plar_twky_fld_ra.
func NewParentTableJoin[TDP DBItemI, WDP interface {
	DBItemI
	ChildItemI
	GetParentItemField() ParentItemField[TDP]
}](parentItem TDP, childItem WDP) TableJoinI {
	return &parentTableJoin{
		item:    childItem,
		joinFld: childItem.GetParentItemField(),
	}
}

// Wrstar_twki_takl returns a Query for child records of type WDP belonging to plar_twky using plar_twky's connection.
func ChildItemsQuery[WDP interface {
	DBItemI
	GetParentItemField() ParentItemField[TDP]
}, TDP DBItemI](parentItem TDP) Query[WDP] {
	childItem := NewGenericItemPtr[WDP]()

	sel := NewQuery(parentItem.GetDBItemBase().Conn, childItem)
	sel.S.Where(childItem.GetParentItemField(), "=", parentItem.GetID())
	return sel
}

// Wrstar_twki_takl2 returns a Query on mcon for child records of type WDP belonging to plar_twky.
func ChildItemsQueryWithConn[WDP interface {
	DBItemI
	GetParentItemField() ParentItemField[TDP]
}, TDP DBItemI](conn *DBConnection, parentItem TDP) Query[WDP] {
	childItem := NewGenericItemPtr[WDP]()

	sel := NewQuery(conn, childItem)
	sel.S.Where(childItem.GetParentItemField(), "=", parentItem.GetID())
	return sel
}

// Wrstar_twki_der_takl returns a Query for child records of type WDP matching any parent in plar_twky.
func ChildItemsMultiQuery[WDP interface {
	DBItemI
	GetParentItemField() ParentItemField[TDP]
}, TDP DBItemI](conn *DBConnection, parentItem []TDP) Query[WDP] {
	childItem := NewGenericItemPtr[WDP]()

	return ChildItemsMultiQueryByField[WDP](conn, parentItem, childItem.GetParentItemField())
}

// Wrstar_twki_der_takl1 returns a Query for child records of type WDP whose plar_trl_fld matches any primary key in plar_twky.
func ChildItemsMultiQueryByField[WDP DBItemI, TDP DBItemI](conn *DBConnection, parentItem []TDP, parentJoinFld Field) Query[WDP] {

	idFields := MapFields(parentItem, func(p TDP) Field {
		return p.PrimaryField()
	})

	ids := FieldsToAnyKeys(idFields)

	sel := NewQuery(conn, NewGenericItemPtr[WDP]())
	sel.S.AddWhere(&WhereIn[any]{parentJoinFld, IN, ids})
	sel.S.Limit = NoLimit

	return sel
}

// GenericPointerTwkyJwrKa allocates a new zero-value instance behind generic pointer type TwkyDwl via reflection.
func NewGenericItemPtr[TwkyDwl any]() TwkyDwl {
	return reflect.New(reflect.TypeFor[TwkyDwl]().Elem()).Interface().(TwkyDwl)
}

// FieldName returns the SQL column name for Field f, using BlFldNwmLri if implemented or falling back to FieldNameReflect.
func FieldName(f Field) string {

	hasFieldName, ok := f.(HasFieldName)
	if ok {
		return hasFieldName.FieldName()
	}

	return FieldNameReflect(f)
}

// FieldNameReflect derives a lowercase SQL column name from the concrete type name of Field f via cached reflection.
func FieldNameReflect(f Field) string {
	t := reflect.TypeOf(f)
	if cached, ok := fieldNameCache.Load(t); ok {
		return cached.(string)
	}
	colName := strings.ToLower(t.Elem().Name())
	fieldNameCache.Store(t, colName)
	return colName
}

// BlFld is a marker interface for alternate/wrapped fields excluded from default reflection field collection.
type UnwrapFieldI interface {
	UnwrapField() Field
}

// Brkhe collects all selectable fields of type f on item using reflection, starting with item.PrimaryField().
func FieldsOfType[f Field](item DBItemI) []f {
	selFields := []f{}

	// dh de lparh che kwm Table default ID blh wi
	// nw che gana aw blh_ID iwzai ph Table ke wanchwl shi
	selFields = append(selFields, item.PrimaryField().(f))

	GetFields1(item, func(colName string, parent reflect.Type, fld reflect.Value) {
		//sql_logger.Println(fld.Type())
		switch s := fld.Interface().(type) {
		case *IDField:
		case UnwrapFieldI:
		case IsPrimaryField:
		case f:
			selFields = append(selFields, s)
		}

	})

	return selFields
}

// FldwnhReflectRa collects all non-primary Field pointers on twky via reflection.
func GetFieldsReflect(item any) []Field {
	selFields := []Field{}
	GetFields1(item, func(colName string, parent reflect.Type, fld reflect.Value) {
		//sql_logger.Println(fld.Type())
		switch s := fld.Interface().(type) {
		case *IDField:
		case UnwrapFieldI:
		case IsPrimaryField:
		case Field:
			selFields = append(selFields, s)
		}

	})

	return selFields
}

// TwkyBrkheRa returns item fields via Takl_brkhe when available, falling back to reflection via Brkhe.
func GetItemFields(item DBItemI) []Field {
	selFields := item.SelectFields()
	if len(selFields) != 0 {
		return selFields
	}

	return FieldsOfType[Field](item)
}

// FldStr formats a table-qualified (and aggregate-wrapped if applicable) SQL expression for Field f in takl's main table.
func QualifiedField(sel SelectI, f Field) string {
	return QualifiedTableField(sel, sel.GetSelectBasic().Table, f)
}

// QualifiedTableField formats a table-qualified (and aggregate/date-function wrapped if applicable) SQL expression for Field f on table tbl.
func QualifiedTableField(sel SelectI, tbl string, f Field) string {
	fullFieldName := tbl + "." + FieldName(f)
	var aggType AggregateType
	hasAgg := false
	switch s := f.(type) {
	case interface{ GetType() AggregateType }:
		aggType = s.GetType()
		hasAgg = true
	case interface{ Fld_chargy() AggregateType }:
		aggType = s.Fld_chargy()
		hasAgg = true
	}
	if hasAgg {
		if sel.GetSelectBasic().DBConnection.IsSQLite {
			switch aggType {
			case AggMonth:
				fullFieldName = fmt.Sprintf("strftime('%%m', %s)", fullFieldName)
			case AggYear:
				fullFieldName = fmt.Sprintf("strftime('%%Y', %s)", fullFieldName)
			case AggCount:
				fullFieldName = string(aggType) + "(1)"
			case AggSum:
				fullFieldName = fmt.Sprintf("COALESCE(SUM(%s), 0)", fullFieldName)
			default:
				fullFieldName = string(aggType) + "(" + fullFieldName + ")"
			}
		} else {
			switch aggType {
			case AggCount:
				fullFieldName = string(aggType) + "(1)"
			case AggSum:
				fullFieldName = fmt.Sprintf("COALESCE(SUM(%s), 0)", fullFieldName)
			default:
				fullFieldName = string(aggType) + "(" + fullFieldName + ")"
			}
		}
	}

	return fullFieldName
}
