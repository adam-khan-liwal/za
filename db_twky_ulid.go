//go:build ulid

package za

import (
	"database/sql"

	"github.com/oklog/ulid/v2"
)

// PrimaryFieldType is the Go type used for primary key fields when building with the ulid tag.
type PrimaryFieldType = ulid.ULID

// ForeignKeyField represents a table foreign key field stored as a 16-byte binary ULID.
type ForeignKeyField struct {
	ULIDField
}

// ForeignKeyFieldI is the interface implemented by binary-ULID foreign key fields.
type ForeignKeyFieldI interface {
	IsForeignKeyField()
	TextFieldI
}

// LwmrnyArzshtRa returns the underlying ULID value of the field.
func (f *ULIDField) GetPrimaryValue() ulid.ULID {
	return f.Value
}

// wachwlshw_twky_ID_wrwachwh copies the primary key ULID into the item's Gana field after insertion.
func assignInsertedID(item DBItemI, res sql.Result) error {
	item.GetDBItemBase().ID.SetValue(item.PrimaryKeyField().GetPrimaryValue())

	return nil
}

// InsertNew6 inserts a new database item using a 16-byte binary ULID primary key.
func InsertNew6(conn *DBConnection, item DBItemI, tableName string, fields []Field, assignPK bool, ignore bool, tx *sql.Tx) error {
	if assignPK {
		item.PrimaryKeyField().SetValue(ulid.Make())
	}

	return insertNew(conn, item, tableName, fields, false, false, true, "en", false, tx)
}

// PrimaryKeyIsEmpty reports whether the binary ULID primary key is zero/empty.
func PrimaryKeyIsEmpty(id ulid.ULID) bool {
	return id.IsZero()
}

// PrimaryKeyZero returns the zero ULID value.
func PrimaryKeyZero() PrimaryFieldType {
	return ulid.Zero
}

// setZeroValues is a no-op for binary ULID keys (zero value is already valid).
func setZeroValues(fields []Field) {}

// assignNewPrimaryKey generates and assigns a new binary ULID primary key on item.
func assignNewPrimaryKey(item DBItemI) {
	item.PrimaryKeyField().SetValue(ulid.Make())
}
