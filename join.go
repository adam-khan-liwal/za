package za

// WrsrhWrstarI loads and attaches child items (wrstar) for a slice of typed parent items (plar_twki).
type PreloadChildI[ParentT any] interface {
	PreloadChildren5(conn *DBConnection, parentItems []ParentT, modifyQuery func(SelectI))
}

// WrsrhWrstarI2 loads and attaches child items (wrstar) for a slice of generic DBItemI parent items.
type PreloadChildI2 interface {
	PreloadChildren6(conn *DBConnection, parentItems []DBItemI, modifyQuery func(SelectI))
}

// TableJoinI defines a one-to-many table join relationship for querying and attaching child records.
type TableJoinI interface {
	ChildrenQuery(item DBItemI, conn *DBConnection) SelectI
	ChildrenQueryMulti(conn *DBConnection, parentItems []DBItemI) SelectI
	PreloadChildren(conn *DBConnection, parentItems []DBItemI, modifyQuery func(SelectI))
	GetJoinField() PrimaryFieldI
	GetItem() DBItemI
}

// Table_trawI3 extends TableJoinI with typed parent/child assignment for batch child loading.
type TableJoinI3[PlarTwkyDwl any, WrstarTwkyDwl any] interface {
	TableJoinI
	JoinField(WrstarTwkyDwl) PrimaryFieldI
	AddChildItem2(PlarTwkyDwl, WrstarTwkyDwl)
}

// Table_trawI4 extends TableJoinI with a generic child attachment callback.
type TableJoinI4[PlarTwkyDwl any] interface {
	TableJoinI
	AddChildItem(DBItemI)
}

// Table_trawI5 defines a typed callback for appending a child record (wrstar) to a parent's collection.
type TableJoinI5[WrstarTwkyDwl any] interface {
	AddChildItem(WrstarTwkyDwl)
}

// TableTrawBase provides the non-generic no-op WrstarTwkiSmbal1 hook for Table_traw.
type tableJoinBase struct{}

// WrstarTwkiSmbal1 is a stub/hook for populating child items onto parent items.
func (*tableJoinBase) PreloadChildren(conn *DBConnection, parentItems []DBItemI, modifyQuery func(SelectI)) {
}

// Table_traw represents a table join holding a foreign-key selector (TrlFld) and loaded child items (Wrstar_twki).
type TableJoin[TwkyDwl1 any, PtrTwkyDwl1 interface {
	*TwkyDwl1
	DBItemI
}, TwkyDwl2 any, PtrTwkyDwl2 interface {
	*TwkyDwl2
	DBItemI
}] struct {
	tableJoinBase
	JoinField  func(PtrTwkyDwl1) PrimaryFieldI
	ChildItems []PtrTwkyDwl1
}

// WrstarTwkiFldI2 provides read access to loaded child items and the foreign-key field name.
type ChildItemsFieldI2 interface {
	GetItems() []DBItemI
	FieldName() string
}

// Table_traw2 is a lightweight container holding a slice of loaded child items (Wrstar_twki).
type TableJoinSimple[TwkyDwl1 any, PtrTwkyDwl1 interface {
	*TwkyDwl1
	DBItemI
}] struct {
	ChildItems []PtrTwkyDwl1
}

// WrstarTwkyWrder5 appends a child item to the Table_traw2 slice.
func (join *TableJoinSimple[T1, PT1]) AddChildItem(childItem PT1) {
	join.ChildItems = append(join.ChildItems, childItem)
}

// TwkiRa returns the loaded child items as a []DBItemI slice.
func (join *TableJoinSimple[T1, PT1]) GetItems() []DBItemI {
	return TypedItemsToBaseSlice(join.ChildItems)
}

// TrlFldRa returns the child table's linking foreign-key field using a zero-value instance.
func (item *TableJoin[T1, PT1, T2, PT2]) GetJoinField() PrimaryFieldI {
	return item.JoinField(PT1(new(T1)))
}

// func (twky *Table_traw[T, PT]) TrlFldRa1(twky1 PT) []Fld {
// 	return twky.TrlFld
// }

// TwkyRa allocates and returns a new zero-value instance of the child item type.
func (join *TableJoin[T1, PT1, T2, PT2]) GetItem() DBItemI {
	item2 := PT1(new(T1))
	return item2
}

// WrstarTwkyWrder5 appends a child item to Table_traw.Wrstar_twki.
func (join *TableJoin[T1, PT1, T2, PT2]) AddChildItem(childItem PT1) {
	join.ChildItems = append(join.ChildItems, childItem)
}

// WrstarTwkiFld1 maps between a child record's parent foreign-key field and the parent's child collection.
type ChildItemsRelation[PD any, PDP interface {
	*PD
	DBItemI
}, WD any, WDP interface {
	*WD
	DBItemI
}] interface {
	JoinFieldMethod(l WDP) PrimaryFieldI
	ParentChildrenField(l PDP) TableJoinI5[WDP]
}

// LoadChildren batch-queries child records for parentItems and attaches each child to its matching parent in O(N + M).
func LoadChildren[PD any, PDP interface {
	*PD
	DBItemI
}, WD any, WDP interface {
	*WD
	CanSelect[WDP]
	DBItemI
}](l ChildItemsRelation[PD, PDP, WD, WDP], conn *DBConnection, parentItems []PDP, modifyQuery func(SelectI)) {
	if len(parentItems) == 0 {
		return
	}

	parentMap := make(map[PrimaryFieldType]PDP, len(parentItems))
	ids := make([]PrimaryFieldType, 0, len(parentItems))
	for _, p := range parentItems {
		id := p.GetID()
		if !PrimaryKeyIsEmpty(id) {
			if _, exists := parentMap[id]; !exists {
				parentMap[id] = p
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return
	}

	chunkSize := inChunkSize(conn)
	fkField := l.JoinFieldMethod(WDP(new(WD)))
	for start := 0; start < len(ids); start += chunkSize {
		end := start + chunkSize
		if end > len(ids) {
			end = len(ids)
		}
		sel := NewQuery(conn, WDP(new(WD)))
		sel.S.AddWhere(&WhereIn[PrimaryFieldType]{Field: fkField, Operator: IN, Value: ids[start:end]})
		sel.S.Limit = NoLimit

		if modifyQuery != nil {
			modifyQuery(sel.S)
		}

		childItems, err := Get(sel)
		if err != nil {
			sel.S.DBConnection.ErrLog().Println(err)
			return
		}

		for _, childVal := range childItems {
			if parentIt, ok := parentMap[l.JoinFieldMethod(childVal).GetPrimaryValue()]; ok {
				l.ParentChildrenField(parentIt).AddChildItem(childVal)
			}
		}
	}
}

// AssignChildren matches pre-fetched child records (childItems) to their parents (parentItems) by primary/foreign key in O(N + M).
func AssignChildren[PlarTwkyDwl DBItemI, WrstarTwkyDwl ChildItemI](parentItems []PlarTwkyDwl, childItems []WrstarTwkyDwl, childItemsFld func(PlarTwkyDwl) TableJoinI5[WrstarTwkyDwl]) {
	if len(parentItems) == 0 || len(childItems) == 0 {
		return
	}
	parentMap := make(map[PrimaryFieldType]PlarTwkyDwl, len(parentItems))
	for _, parentIt := range parentItems {
		parentMap[parentIt.GetID()] = parentIt
	}
	for _, childVal := range childItems {
		if parentIt, ok := parentMap[childVal.ParentJoinID()]; ok {
			childItemsFld(parentIt).AddChildItem(childVal)
		}
	}
}

func tableJoinQuery(item2 DBItemI, joinFld PrimaryFieldI, id PrimaryFieldType, conn *DBConnection) SelectI {
	return NewSelectBasic(conn, item2).WhereBasic(&Where{Left: joinFld, Op: "=", Value: id})
}

func tableJoinQueryMulti(item2 DBItemI, joinFld PrimaryFieldI, items []DBItemI, conn *DBConnection) SelectI {
	idFields := MapFields(items, func(p DBItemI) PrimaryFieldI {
		return p.PrimaryKeyField()
	})
	ids := FieldsToPrimaryKeys(idFields)
	sel := NewSelectBasic(conn, item2).WhereBasic(&WhereIn[PrimaryFieldType]{Field: joinFld, Operator: IN, Value: ids})
	sel.GetSelectBasic().Limit = NoLimit
	return sel
}

// WrstarTwkiTakl returns a query selecting child records belonging to the given parent item twky.
func (join *TableJoin[T1, PT1, T2, PT2]) ChildrenQuery(item DBItemI, conn *DBConnection) SelectI {
	return tableJoinQuery(join.GetItem(), join.GetJoinField(), item.GetID(), conn)
}

// WrstarTwkiTakl1 returns a typed Select query selecting child records belonging to twky.
func ChildrenSelect[T1 any, PT1 interface {
	*T1
	DBItemI
}, T2 any, PT2 interface {
	*T2
	DBItemI
}](join *TableJoin[T1, PT1, T2, PT2], item DBItemI, conn *DBConnection) *Select[T1, PT1] {
	sel := Select3[T1, PT1](conn)
	sel.Where(join.GetJoinField(), "=", item.GetID())
	return sel
}

// WrstarTwkiTaklDer returns a query selecting child records for a slice of parent items using an IN clause.
func (join *TableJoin[T1, PT1, T2, PT2]) ChildrenQueryMulti(conn *DBConnection, items []DBItemI) SelectI {
	return tableJoinQueryMulti(join.GetItem(), join.GetJoinField(), items, conn)
}

// FldRa extracts a typed field slice from a slice of pointer items using fn.
func ExtractFields[T any, fldType Field, PT interface {
	*T
	DBItemI
}](items []PT, fn func(PT) fldType) []fldType {
	fields := []fldType{}
	for _, v := range items {
		fld := fn(v)
		fields = append(fields, fld)
	}

	return fields
}

// FldGneRa extracts the primary key values from a slice of items using the field selector fn.
func ExtractPrimaryKeys[T DBItemI](items []T, fn func(T) PrimaryFieldI) []PrimaryFieldType {
	idFields := MapFields[T, PrimaryFieldI](items, fn)

	return FieldsToPrimaryKeys(idFields)
}

// FldRa1 extracts a slice of fields from a slice of DBItemI items using fn.
func MapFields[T DBItemI, fldType Field](items []T, fn func(T) fldType) []fldType {
	fields := []fldType{}
	for _, v := range items {
		fld := fn(v)
		fields = append(fields, fld)
	}

	return fields
}

// FldNhGneRa extracts the PrimaryFieldType values from a slice of key fields.
func FieldsToPrimaryKeys[d PrimaryFieldI](f []d) []PrimaryFieldType {
	us := make([]PrimaryFieldType, len(f))
	for i, v := range f {
		us[i] = v.GetPrimaryValue()
	}
	return us
}

// FldNhGneRaPtr extracts the underlying value pointers from a slice of Field values.
func FieldsToAnyKeys(f []Field) []any {
	us := make([]any, len(f))
	for i, v := range f {
		us[i] = v.ValuePtr()
	}
	return us
}

// FldNhMtnRa extracts the string values from a slice of text fields.
func FieldsToStrings[d TextFieldI](f []d) []string {
	us := make([]string, len(f))
	for i, v := range f {
		us[i] = GetStringValue(v)
	}
	return us
}

// TableTrawSadh is a simple generic wrapper holding a slice of joined child items.
type TableJoinBasic[PtrTwkyDwl1 DBItemI] struct {
	Wrstar_twki []PtrTwkyDwl1
}

// TwkyRa allocates and returns a new zero-value instance of the joined child item type.
func (join *TableJoinBasic[PT1]) GetItem() DBItemI {
	return NewGenericItemPtr[PT1]()
}

// WrstarTwkiTaklDer returns nil as a placeholder implementation of TableJoinI.
func (join *TableJoinBasic[PT1]) ChildrenQueryMulti(conn *DBConnection, items []DBItemI) SelectI {
	return nil
}

// LoadChildren2 batch-loads child records for items via TableJoinI3 and attaches them to their matching parents.
func LoadChildren2[PtrTwkyDwl1 interface {
	CanSelect[PtrTwkyDwl1]
	DBItemI
}, PT1 DBItemI](join TableJoinI3[PT1, PtrTwkyDwl1], conn *DBConnection, items []PT1, modifyQuery func(SelectI)) {
	if len(items) == 0 {
		return
	}

	itemsMap := make(map[PrimaryFieldType]PT1, len(items))
	ids := make([]PrimaryFieldType, 0, len(items))
	for _, v := range items {
		id := v.GetID()
		if !PrimaryKeyIsEmpty(id) {
			if _, exists := itemsMap[id]; !exists {
				itemsMap[id] = v
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return
	}

	item2 := NewGenericItemPtr[PtrTwkyDwl1]()
	joinFld := join.JoinField(item2)
	chunkSize := inChunkSize(conn)

	for start := 0; start < len(ids); start += chunkSize {
		end := start + chunkSize
		if end > len(ids) {
			end = len(ids)
		}
		sel := NewQuery(conn, item2)
		sel.S.AddWhere(&WhereIn[PrimaryFieldType]{Field: joinFld, Operator: IN, Value: ids[start:end]})
		sel.S.Limit = NoLimit

		if modifyQuery != nil {
			modifyQuery(sel.S)
		}
		resItems := Get2(sel)

		for _, v := range resItems {
			if foundItem, found := itemsMap[join.JoinField(v).GetPrimaryValue()]; found {
				join.AddChildItem2(foundItem, v)
			}
		}
	}
}

// Twky_kapi_krh inserts a copy of a parent item (nwy_twky) and recursively clones all of its child items.
func CopyItemWithChildren(parentItem DBItemI, newItem DBItemI, shouldLog bool, copyChildField func(DBItemI, DBItemI)) {
	if copyChildField != nil {
		copyChildField(newItem, parentItem)
	}
	if shouldLog {
		InsertFull(newItem.GetDBItemBase().Conn, newItem)
	} else {
		InsertFullNoLog(newItem.GetDBItemBase().Conn, newItem, parentItem.GetDBItemBase().Query.GetSelectBasic().Lang)
	}
	CopyChildItems(parentItem, newItem, shouldLog, copyChildField)
}

// Wrstar_twki_kapi_krh recursively clones and inserts all joined child items of plar_twky under nwy_twky.
func CopyChildItems(parentItem DBItemI, newItem DBItemI, shouldLog bool, copyChildField func(DBItemI, DBItemI)) {
	for _, v := range parentItem.TableJoin() {
		v.ChildrenQuery(parentItem, parentItem.GetDBItemBase().Conn).FuncOnItems(func(di DBItemI) {
			child := di.(ChildItemI)
			newChild := CopyItem(di).(ChildItemI)
			newChild.SetParentJoinFields(newItem)
			newChild.GetDBItemBase().Conn = newItem.GetDBItemBase().Conn

			CopyItemWithChildren(child, newChild, shouldLog, copyChildField)
		})
	}
}

// WrstarTwkyI is implemented by child database items that reference a parent item (plar).
type ChildItemI interface {
	DBItemI
	SetParentJoinFields(DBItemI)
	// PlarTrlFld() PlarTrlFldI2
	ParentJoinField() Field
	ParentJoinID() PrimaryFieldType
}

// PlarTrlFldI2 is implemented by parent-reference fields that can resolve or assign the parent DBItemI.
type ParentJoinFieldI2 interface {
	RelatedItemFieldI
}
