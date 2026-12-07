//go:build int

package za

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strconv"
)

// PrimaryFieldType is the Go type used for primary key fields when building with the int tag.
type PrimaryFieldType = int64

// SQLType returns the SQL column type for an integer primary key field.
func (f *PrimaryField) SQLType(conn *DBConnection) string {
	return "INTEGER"
}

// func (f *PrimaryField) Smbal(v any) {
// 	switch s := v.(type) {
// 	case int:
// 		f.Value = int64(s)
// 	case int64:
// 		f.Value = s
// 	default:
// 		Error_logger.Println("lwrmny ID shmer ndh ID:", v)
// 	}
// }

// ForeignKeyField represents a table foreign key field backed by an integer column.
type ForeignKeyField struct {
	IntegerField
}

// IntegerFieldStr represents an integer database field whose value is stored in Go as a string.
type IntegerFieldStr struct {
	baseField[string]
}

// SmbalStrArzsht sets the field's string representation of the integer value.
// func (f *IntegerFieldStr) SmbalStrArzsht(v string) { f.Value = IntStr(v) }
func (f *IntegerFieldStr) SetStringValue(v string) { f.Value = v }

// ArzshtPtr returns a pointer to the underlying IntStr for SQL scanning and binding.
func (f *IntegerFieldStr) ValuePtr() any { return (*IntStr)(&f.Value) }

// SQLType returns the SQL column type ("INTEGER") for IntegerFieldStr.
func (f *IntegerFieldStr) SQLType(conn *DBConnection) string { return "INTEGER" }

// IntStr is a string type that implements sql.Scanner and driver.Valuer for integer columns.
type IntStr string

// Scan implements sql.Scanner by formatting the scanned database value as a string.
func (id *IntStr) Scan(src interface{}) error {
	*id = IntStr(fmt.Sprint(src))
	return nil
}

// Value implements driver.Valuer by parsing the string as a base-10 int64.
func (is *IntStr) Value() (driver.Value, error) {
	intval, err := strconv.ParseInt(string(*is), 10, 64)
	if err != nil {
		return nil, err
	}
	return intval, nil
}

// LwmrnyArzshtRa returns the primary key value formatted as a string.
//
//	func (f *IntegerFieldStr) SmbalA(v string) {
//		f.SmbalStrArzsht(v)
//	}
func (f *IntegerFieldStr) GetPrimaryValue() string {
	return fmt.Sprint(f.Value)
}

// ForeignKeyFieldI is the interface implemented by table foreign key fields.
type ForeignKeyFieldI interface {
	IsForeignKeyField()
	Field
	// IntegerFieldI
}

// SQLType returns the SQL column type ("INTEGER") for a ForeignKeyField.
func (f *ForeignKeyField) SQLType(conn *DBConnection) string {
	return "INTEGER"
}

// wachwlshw_twky_ID_wrwachwh sets the item's Gana (primary key) from sql.Result.LastInsertId after insertion.
func assignInsertedID(item DBItemI, res sql.Result) error {
	lastID, err := res.LastInsertId()
	if err != nil {
		return err
	}

	dbObj := item.GetDBItemBase()
	dbObj.ID.Value = lastID

	return nil
}

// InsertNew6 inserts a new database item using integer auto-increment or ULID-string primary keys.
func InsertNew6(conn *DBConnection, item DBItemI, tableName string, fields []Field, hasAutoPK bool, idAsStr bool, tx *sql.Tx) error {
	if hasAutoPK {
		id := item.PrimaryField()
		ulidField, ok := id.(*ULIDStrIDField)
		if ok {
			ulidField.Value = NewULIDString()

			return insertNew(conn, item, tableName, fields, false, false, true, "en", false, tx)
		}
	}

	return insertNew(conn, item, tableName, fields, hasAutoPK, idAsStr, true, "en", false, tx)
}

// PrimaryKeyIsEmpty reports whether an integer primary key is zero/empty.
func PrimaryKeyIsEmpty(id int64) bool {
	return id == 0
}

// PrimaryKeyZero returns the zero value for an integer primary key.
func PrimaryKeyZero() PrimaryFieldType {
	return 0
}

// setZeroValues is a no-op for integer keys (only required for ulidstr).
func setZeroValues(fields []Field) {

}

// assignNewPrimaryKey is a no-op for auto-increment integer keys (except ULIDStrIDField).
func assignNewPrimaryKey(item DBItemI) {
	if ulidField, ok := item.PrimaryField().(*ULIDStrIDField); ok {
		ulidField.Value = NewULIDString()
	}
}
