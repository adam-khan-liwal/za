package za

import (
	"database/sql"
	"reflect"

	"github.com/oklog/ulid/v2"
)

// DBItemI is the core interface implemented by all database model structs in the za ORM.
type DBItemI interface {
	GetDBItemBase() *DBItem
	PrimaryField() Field
	PrimaryKeyField() PrimaryFieldI
	CustomTableName() string
	GetID() PrimaryFieldType
	TableJoin() []TableJoinI
	SelectFields() []Field
	DefaultInsertFields() []Field
	GetName(DBItemI, string) string
}

// HasSelectFields is implemented by models that return their selectable fields without reflection.
type HasSelectFields interface {
	SelectFields() []Field
}

// DBKalmDwl describes a database column's SQL type, default value, and collation.
type DBColumnType struct {
	Type         string
	DefaultValue string
	Collation    string
}

// BlFldNwmLri is implemented by fields that explicitly declare their SQL column name.
type HasFieldName interface {
	FieldName() string
}

// IsPrimaryField is implemented by fields that act as a table's primary key.
type IsPrimaryField interface {
	IsPrimaryField() bool
}

// DbTwkyKalmwnh is a marker interface for standard metadata columns embedded in DBTwky.
type DBItemColumn interface {
	DBItemColumn()
	Field
}

// Gana is the standard primary key column field ("gana") embedded in DBTwky.
type IDField struct{ PrimaryField }

// Fld_nwm returns the SQL column name "gana".
func (d *IDField) FieldName() string {
	return "gana"
}

// Sis_nith is the record creation timestamp column ("sis_nith") embedded in DBTwky.
type CreatedAtField struct{ DatetimeField }

// Fld_nwm returns the SQL column name "sis_nith".
func (d *CreatedAtField) FieldName() string {
	return "sis_nith"
}

// PwrmhDwl returns the form field type identifier ("nithwkht") for Sis_nith.
func (d *CreatedAtField) FormType() string {
	return "nithwkht"
}

// FldLbl returns the localization label key for Sis_nith.
func (d *CreatedAtField) FieldLabel() string {
	return "LBL_ACHWLW_WKHT"
}

// Smwn_nith is the record last-updated timestamp column ("smwn_nith") embedded in DBTwky.
type UpdatedAtField struct{ DatetimeField }

// Fld_nwm returns the SQL column name "smwn_nith".
func (d *UpdatedAtField) FieldName() string {
	return "smwn_nith"
}

// FldLbl returns the localization label key for Smwn_nith.
func (d *UpdatedAtField) FieldLabel() string {
	return "LBL_SMKR"
}

// PwrmhDwl returns the form field type identifier ("nithwkht") for Smwn_nith.
func (d *UpdatedAtField) FormType() string {
	return "nithwkht"
}

// LID represents a short text key column ("ID").
type ShortIDField struct{ TextFieldVarchar10 }

// Fld_nwm returns the SQL column name "ID".
func (ShortIDField) FieldName() string {
	return "ID"
}

// ID_jwrkrh generates and returns a new ULID string identifier.
func (ShortIDField) NewID() string {
	return generateID()
}

// generateID creates a new ULID string using github.com/oklog/ulid/v2.
func generateID() string {
	return ulid.Make().String()
}

// DbTwkyKalmwnh marks Gana as a standard DBTwky metadata column.
func (IDField) DBItemColumn() {}

// DbTwkyKalmwnh marks Sis_nith as a standard DBTwky metadata column.
func (CreatedAtField) DBItemColumn() {}

// DBTwky is the base struct embedded by all database models, holding connection state, table metadata, primary key (Gana), and timestamps (Sis_nith, Smwn_nith).
type DBItem struct {
	Conn      *DBConnection `json:"-"` // Deprecated: Don't use
	Query     SelectI       `json:"-"`
	Table     string
	ID        IDField
	CreatedAt CreatedAtField
	UpdatedAt UpdatedAtField
}

// ID returns the primary key value of the item.
func (d *DBItem) GetID() PrimaryFieldType {
	return d.ID.Value
}

// TlwalAchwlFldwnh returns the default fields automatically included on insert.
func (d *DBItem) DefaultInsertFields() []Field {
	return []Field{}
}

// Takl_brkhe returns the list of fields selected by default; empty falls back to reflection.
func (d *DBItem) SelectFields() []Field {
	return []Field{}
}

// DbTwky_takl_brkhe returns the three standard DBTwky metadata fields (Gana, Sis_nith, Smwn_nith).
func DBItemSelectFields(t *DBItem) []Field {
	return []Field{
		&t.ID,
		&t.CreatedAt,
		&t.UpdatedAt,
	}
}

// GetDBItemBase returns the DBTwky struct pointer itself.
func (t *DBItem) GetDBItemBase() *DBItem {
	return t
}

// PrimaryField returns the Gana primary key field.
func (d *DBItem) PrimaryField() Field {
	return &d.ID
}

// Lwrmny_ID_fld_shmer returns the Gana field as a LwmrnyFldI key interface.
func (d *DBItem) PrimaryKeyField() PrimaryFieldI {
	return &d.ID
}

// BlTableNwmRa returns an empty custom table name by default, deferring to the model or reflection.
func (d *DBItem) CustomTableName() string {
	return ""
}

// func (d *DBTwky) NwmRa(a DBTwkyI, zbh string) string {
// 	return ""
// }

// WrsrhFldRa locates and returns the WrsrhFld (foreign-key relation field) on twky matching the concrete type of f.
func GetRelationField(item DBItemI, f Field) RelationField {
	var found RelationField
	GetFields1(item, func(colName string, parent reflect.Type, fld reflect.Value) {
		switch b := fld.Interface().(type) {
		case RelationField:
			//log.Println("s = ", reflect.TypeOf(b))
			// log.Println("b = ", fld.Type())
			if fld.Type() == reflect.TypeOf(f) {
				found = b
			}
		}
	})
	return found
}

// Model provides the typed NewInstance() PT method required by CanSelect[PT]
// using a single pointer type parameter so all models share one GCShape.
type Model[PT DBItemI] struct{}

// NewInstance allocates and returns a new zero-value instance of PT.
func (*Model[PT]) NewInstance() PT {
	return NewGenericItemPtr[PT]()
}

// CopyTyped returns a typed shallow copy of item.
func CopyTyped[T any, PT interface {
	*T
	DBItemI
}](item PT) PT {
	var a = PT(new(T))
	*a = *item
	return a
}

// CopyItem returns a shallow copy of item as a DBItemI.
func CopyItem(item DBItemI) DBItemI {
	val := reflect.ValueOf(item).Elem()
	dst := reflect.New(val.Type())
	dst.Elem().Set(val)
	return dst.Interface().(DBItemI)
}

// NewEmpty allocates and returns a new zero-value instance of item's concrete type as a DBItemI.
// If item defines a custom NewEmpty() DBItemI method, it is called instead.
func NewEmpty(item DBItemI) DBItemI {
	if custom, ok := item.(interface{ NewEmpty() DBItemI }); ok {
		return custom.NewEmpty()
	}
	return reflect.New(reflect.TypeOf(item).Elem()).Interface().(DBItemI)
}

// TableItem is an alias for DBItemI.
type TableItem = DBItemI

// MconTxI provides access to both a DBConnection and an optional active SQL transaction.
type ConnTxI interface {
	GetConn() *DBConnection
	GetTx() *sql.Tx
}

// IDULIDSTR represents a primary key field ("gana") backed by a 27-character prefixed ULID string.
type ULIDStrIDField struct {
	ULIDStrField
}

// Fld_nwm returns the SQL column name "gana".
func (f *ULIDStrIDField) FieldName() string {
	return "gana"
}

// TableIDFldDh marks IDULIDSTR as a table key field.
func (f *ULIDStrIDField) IsForeignKeyField() {}

// MahaUlidIDJwrkrh generates a new 27-character primary key string prefixed with "A" followed by a 26-character ULID.
func NewULIDString() string {
	return "A" + ulid.Make().String()
}
