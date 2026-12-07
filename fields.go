package za

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/shopspring/decimal"
)

// Field is the base interface implemented by every ORM column field type.
type Field interface {
	GetValue() any
	ValuePtr() any

	// klh che json nh arzsht razi nw twl string wi
	SetStringValue(m string)

	// Fld_nwm() string
}

// TrySetStringValueI is an optional interface for fields that report parse errors when setting from a string.
type TrySetStringValueI interface {
	TrySetStringValue(m string) error
}

// DwlLri is an optional interface for fields that override SQL column type generation.
type HasSQLType interface {
	SQLType(conn *DBConnection) string
}

// GetStringValue returns the string representation of f.
func GetStringValue(f Field) string {
	if tf, ok := f.(TextFieldI); ok {
		return tf.GetStringValue()
	}
	return fmt.Sprint(f.GetValue())
}

// UlidStrFld represents a 27-character ASCII-encoded ULID string column field.
type ULIDStrField struct {
	baseField[string]
}

// ArzshtRaStr returns the underlying ULID string value.
func (f *ULIDStrField) GetValueStr() string {
	return f.Value
}

// SmbalStrArzsht assigns the field value from string m.
func (f *ULIDStrField) SetStringValue(m string) { f.Value = m }

// LwmrnyArzshtRa returns the ULID string value as a primary/foreign key value.
func (f *ULIDStrField) GetPrimaryValue() string {
	return f.Value
}

// GetStringValue returns the string value of the field.
func (f *ULIDStrField) GetStringValue() string {
	return f.Value
}

// UlidFld represents a 16-byte binary ULID column field.
type ULIDField struct {
	baseField[ulid.ULID]
	// Arzsht string
}

// ArzshtRaStr returns the Crockford Base32 string representation of the ULID.
func (f *ULIDField) GetValueStr() string {
	return f.Value.String()
}

// GetStringValue returns the Base32 string representation of the ULID.
func (f *ULIDField) GetStringValue() string {
	return f.Value.String()
}

// TrySetStringValue parses string v (converting legacy numeric IDs if shorter than 26 chars) into the ULID field.
func (f *ULIDField) TrySetStringValue(v string) error {
	u, err := ulid.Parse(padNewID(v))
	if err != nil {
		return err
	}
	f.Value = u
	return nil
}

// SetStringValue parses string v (converting legacy numeric IDs via padNewID if shorter than 26 chars) into the ULID field.
func (f *ULIDField) SetStringValue(v string) {
	_ = f.TrySetStringValue(v)
}

// pad_nwe_ID converts legacy numeric ID strings shorter than 26 characters into ULID strings.
func padNewID(s string) string {

	if len(s) < 26 {
		s = ParseULID(s).String()
	}

	return s
}

// CacheFld is implemented by localized/cached text fields whose SQL column name varies by language (zbh).
type CacheField interface {
	TextFieldI
	CacheColumnName(lang string) string
}

// ChrthhFld is implemented by fields that supply a filter condition for a model.
type WhereField[TwkyDwl DBItemI] interface {
	Where() any
}

// ShmerFldI is implemented by integer-backed numeric fields.
type IntFieldI interface {
	Field
	GetIntValue() int64
}

// DecimalFldI is implemented by fixed-point decimal fields.
type DecimalFieldI interface {
	Field
	GetDecimalValue() decimal.Decimal
}

// TkyFldI is implemented by spatial 2D point fields.
type PointFieldI interface {
	Field
	GetPointValue() Point
}

// TextFieldI is implemented by string-valued fields.
type TextFieldI interface {
	Field
	GetStringValue() string
}

// TimestampFieldI is implemented by SQL timestamp fields.
type TimestampFieldI interface {
	Field
	IsTimestampField()
}

// zmafld is the generic base struct storing the typed field value (Arzsht) and providing JSON serialization.
type baseField[typ any] struct {
	Value typ
}

// MarshalJSON serializes the underlying field value directly as JSON.
func (a baseField[D]) MarshalJSON() ([]byte, error) {
	// Returns the string field directly as a JSON string
	return json.Marshal(a.Value)
}

// UnmarshalJSON deserializes JSON data directly into the underlying field value.
func (a *baseField[D]) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &a.Value)
}

// IntegerField represents a 64-bit integer SQL column field.
type IntegerField struct {
	baseField[int64]
}

// ArzshtRa returns the field value as any.
//
//go:inline
func (f *baseField[a]) GetValue() any { return f.Value }

// ArzshtPtr returns a pointer to the underlying value for SQL Scan/Exec calls.
func (f *baseField[a]) ValuePtr() any { return &f.Value }

// SmbalA sets the underlying typed value of the field.
func (f *baseField[a]) SetValue(v a) {
	f.Value = v
}

// LwmrnyArzshtRa returns the int64 value of the IntegerField.
func (f *IntegerField) GetPrimaryValue() int64 {
	return f.Value
}

// TinyIntField represents an 8-bit integer (TINYINT) SQL column field.
type TinyIntField struct {
	baseField[int8]
}

// GeometryFld represents a spatial geometry column field stored as text.
type GeometryField struct {
	TextField
}

// MoneyAmountField represents a high-precision monetary column field (DECIMAL(19,4)).
type MoneyAmountField struct {
	baseField[decimal.Decimal]
}

// DecimalField represents a standard two-decimal-place column field (DECIMAL(10,2)).
type DecimalField struct {
	MoneyAmountField
}

// TimeField represents a SQL TIME column field stored as a string.
type TimeField struct {
	baseField[string]
}

// TimestampField represents a SQL TIMESTAMP column field stored as a string.
type TimestampField struct {
	baseField[string]
}

// WkhtStmpFldDh is a marker method identifying TimestampField as a timestamp field.
func (t *TimestampField) IsTimestampField() {

}

// DateField represents a SQL DATE column field stored as a "YYYY-MM-DD" string.
type DateField struct {
	// Bdlshw bool
	baseField[string]
}

// WkhtRa parses the DateField string ("2006-01-02") into a UTC time.Time.
func (t *DateField) GetTime() time.Time {
	now, err := time.ParseInLocation("2006-01-02", t.Value, time.UTC)
	if err != nil {
	}
	return now
}

// SmbalStrArzsht sets the DateField value from string m.
func (f *DateField) SetStringValue(m string) {
	f.Value = m
}

// DatetimeMilliField represents a millisecond-precision SQL DATETIME(3) column field.
type DatetimeMilliField struct {
	// Bdlshw bool
	baseField[string]
}

// WkhtRa parses the DatetimeMilliField string ("2006-01-02 15:04:05.000") into a UTC time.Time.
func (t *DatetimeMilliField) GetTime() time.Time {
	now, err := time.ParseInLocation("2006-01-02 15:04:05.000", t.Value, time.UTC)
	if err != nil {
	}
	return now
}

// TrySetStringValue parses an ISO-8601 millisecond timestamp string and stores it in SQL DATETIME(3) format.
func (f *DatetimeMilliField) TrySetStringValue(m string) error {
	dt, err := time.Parse(DatetimeMilliLayout, m)
	if err != nil {
		return err
	}
	f.Value = dt.Format("2006-01-02 15:04:05.000")
	return nil
}

// SetStringValue parses an ISO-8601 millisecond timestamp string and stores it in SQL DATETIME(3) format.
func (f *DatetimeMilliField) SetStringValue(m string) {
	dt, _ := time.Parse(DatetimeMilliLayout, m)
	f.Value = dt.Format("2006-01-02 15:04:05.000")
}

// DatetimeMilliLayout is the RFC3339-like layout with millisecond precision used to parse incoming timestamps.
const DatetimeMilliLayout = "2006-01-02T15:04:05.000Z07:00"

// TrySetStringValue parses an RFC3339 timestamp string and stores it in SQL DATETIME format.
func (f *DatetimeField) TrySetStringValue(m string) error {
	dt, err := time.Parse(time.RFC3339, m)
	if err != nil {
		return err
	}
	f.Value = FormatDate(dt)
	return nil
}

// SetStringValue parses an RFC3339 timestamp string and stores it in SQL DATETIME format.
func (f *DatetimeField) SetStringValue(m string) {
	dt, _ := time.Parse(time.RFC3339, m)
	f.Value = FormatDate(dt)
}

// DatetimeField represents a SQL DATETIME column field stored as a "YYYY-MM-DD HH:MM:SS" string.
type DatetimeField struct {
	// Bdlshw bool
	baseField[string]
}

// WkhtRa parses the DatetimeField string ("2006-01-02 15:04:05") into a UTC time.Time.
func (t *DatetimeField) GetTime() time.Time {
	now, err := time.ParseInLocation("2006-01-02 15:04:05", t.Value, time.UTC)
	if err != nil {
	}
	return now
}

// NithWkhtMilliFldDh is a marker method identifying DatetimeMilliField as a millisecond datetime field.
func (t *DatetimeMilliField) IsDatetimeMilliField() {

}

// NithWkhtMilliFldI is the interface implemented by millisecond-precision datetime fields.
type DatetimeMilliFieldI interface {
	Field
	IsDatetimeMilliField()
	GetTime() time.Time
}

// NithWkhtFldI is the interface implemented by second-precision datetime fields.
type DatetimeFieldI interface {
	Field
	GetTime() time.Time
}

// TextField represents an unbounded SQL TEXT column field.
type TextField struct {
	baseField[string]
}

// TextFieldVarchar10 represents a SQL VARCHAR(10) column field.
type TextFieldVarchar10 struct {
	TextField
}

// TextFieldVarchar100 represents a SQL VARCHAR(100) column field.
type TextFieldVarchar100 struct {
	TextField
}

// TextFieldVarchar25 represents a SQL VARCHAR(256) column field.
type TextFieldVarchar25 struct {
	TextField
}

// Byte16 represents a fixed 16-byte binary SQL column field.
type Byte16 struct {
	baseField[[]byte]
}

// SmbalStrArzsht implements Field for Byte16 (currently a no-op).
func (f *Byte16) SetStringValue(m string) {
	// copy(f.Arzsht[:], m)
}

// PointField represents a 2D spatial POINT column field.
type PointField struct {
	baseField[Point]
}

// TkyArzshtRa returns the 2D coordinate value (Tky) of the PointField.
func (f *PointField) GetPointValue() Point {
	return f.Value
}

// Tky represents a 2D geographic/planar point with X and Y coordinates.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// DecimalArzshtRa returns the decimal.Decimal value of MoneyAmountField.
func (f *MoneyAmountField) GetDecimalValue() decimal.Decimal { return f.Value }

// GetStringValue returns the string value of TextField.
func (f *TextField) GetStringValue() string { return f.Value }

// ShmerArzshtRa returns the int64 value of IntegerField.
func (f *IntegerField) GetIntValue() int64 { return f.Value }

// ShmerArzshtRa returns the TinyIntField value widened to int64.
func (f *TinyIntField) GetIntValue() int64 { return int64(f.Value) }

// TrySetStringValue unmarshals JSON coordinates into the PointField's Point struct.
func (f *PointField) TrySetStringValue(m string) error {
	return json.Unmarshal([]byte(m), &f.Value)
}

// SetStringValue unmarshals JSON coordinates into the PointField's Point struct.
func (f *PointField) SetStringValue(m string) {
	_ = f.TrySetStringValue(m)
}

// Nith_jwrsht formats a time.Time in standard SQL DATETIME format ("2006-01-02 15:04:05").
func FormatDate(dt time.Time) string {
	return dt.Format("2006-01-02 15:04:05")
}

// SmbalStrArzsht sets the TimeField value from string m.
func (f *TimeField) SetStringValue(m string) { f.Value = m }

// SmbalStrArzsht sets the TimestampField value from string m.
func (f *TimestampField) SetStringValue(m string) { f.Value = m }

// SmbalStrArzsht sets the TextField value from string v.
func (f *TextField) SetStringValue(v string) { f.Value = v }

// TrySetStringValue parses base-10 string v into the IntegerField.
func (f *IntegerField) TrySetStringValue(v string) error {
	i, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return err
	}
	f.Value = i
	return nil
}

// SetStringValue parses base-10 string v into the IntegerField.
func (f *IntegerField) SetStringValue(v string) {
	_ = f.TrySetStringValue(v)
}

// TrySetStringValue parses base-10 string v into the TinyIntField.
func (f *TinyIntField) TrySetStringValue(v string) error {
	i, err := strconv.ParseInt(v, 10, 8)
	if err != nil {
		return err
	}
	f.Value = int8(i)
	return nil
}

// SetStringValue parses base-10 string v into the TinyIntField.
func (f *TinyIntField) SetStringValue(v string) {
	_ = f.TrySetStringValue(v)
}

// TrySetStringValue parses decimal string v into the MoneyAmountField.
func (f *MoneyAmountField) TrySetStringValue(v string) error {
	i, err := decimal.NewFromString(v)
	if err != nil {
		return err
	}
	f.Value = i
	return nil
}

// SetStringValue parses decimal string v into the MoneyAmountField.
func (f *MoneyAmountField) SetStringValue(v string) {
	_ = f.TrySetStringValue(v)
}

// DerArzshtwnhLri is implemented by composite fields (such as PointField) that scan into multiple SQL result columns.
type HasMultiValues interface {
	AllValuePtrs() []any
}

// TwlArzshtwnhPtrRa returns pointers to the X and Y coordinates for scanning ST_X and ST_Y columns.
func (f *PointField) AllValuePtrs() []any {
	return []any{
		&f.Value.X,
		&f.Value.Y,
	}
}

// TableIDFldDh marks UlidStrFld as a table key field.
func (f *ULIDStrField) IsForeignKeyField() {}

// TableIDFldDh marks ForeignKeyField as a table key field.
func (f *ForeignKeyField) IsForeignKeyField() {}
