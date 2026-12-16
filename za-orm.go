package za

import (
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/oklog/ulid/v2"
)

// Kalm is a generic wrapper representing a typed database column field.
type Column[ColumnType any] struct {
	Field ColumnType
}

// NwyWachwhPwrh3 inserts a new typed database item (twky) into mcon and returns the inserted item pointer.
func InsertFullReturn[typ any, PT interface {
	DBItemI
	*typ
}](conn *DBConnection, item PT) (PT, error) {
	return item, InsertFull(conn, item)
}

// NwyWachwhPwrh inserts a database item (twky) into mcon, generating a new primary key.
func InsertFull(conn *DBConnection, item DBItemI) error {
	return InsertNew6(conn, item, TableName(item), GetInsertFields(item), true, false, nil)
}

// NwyWachwhPwrh1 inserts a database item (twky) within transaction tx, generating a new primary key.
func InsertFullTx(conn *DBConnection, item DBItemI, tx *sql.Tx) error {
	return InsertNew6(conn, item, TableName(item), GetInsertFields(item), true, false, tx)
}

// NwyWachwhPwrhIDLri inserts a database item (twky) that already has a primary key assigned.
func InsertFullWithID(conn *DBConnection, item DBItemI) error {
	return InsertNew6(conn, item, TableName(item), GetInsertFields(item), false, false, nil)
}

// NwyWachwh7 inserts a database item with the given fields plus its primary key and default insert fields, generating a new primary key.
func InsertFields(conn *DBConnection, item DBItemI, fields []Field) error {
	// dh nwe gne lparh
	fields = append(fields, item.PrimaryField())
	fields = append(fields, item.DefaultInsertFields()...)

	return InsertNew6(conn, item, TableName(item), fields, true, false, nil)
}

// NwyWachwh8 inserts a database item with the given fields plus its primary key and default insert fields, optionally generating a new primary key.
func InsertFieldsWithIDOption(conn *DBConnection, item DBItemI, fields []Field, newPK bool) error {
	// dh nwe gne lparh
	fields = append(fields, item.PrimaryField())
	fields = append(fields, item.DefaultInsertFields()...)

	return InsertNew6(conn, item, TableName(item), fields, newPK, false, nil)
}

// NwyWachwh9 inserts a database item with the specified fields and a newly generated primary key.
func InsertFieldsRaw(conn *DBConnection, item DBItemI, fields []Field) error {
	// dh nwe gne lparh
	fields = append(fields, item.PrimaryField())

	return InsertNew6(conn, item, TableName(item), fields, true, false, nil)
}

// NwyWachwhPwrhNolog upserts a database item without logging, targeting the localized cache column for cache_zbh.
func InsertFullNoLog(conn *DBConnection, item DBItemI, cacheLang string) error {

	return insertNew(conn, item, TableName(item), GetInsertFields(item), false, false, false, cacheLang, true, nil)
}

// DumpFields logs field names, values, and types to the SQL logger with the given prefix label.
func DumpFields(conn *DBConnection, prefix string, fields []Field) {
	sqlLog := conn.SQLLog()
	for i, f := range fields {
		if f == nil {
			sqlLog.Printf("%s[%d]: <nil>", prefix, i)
			continue
		}
		sqlLog.Printf("%s[%d]: %s = %v (%T)", prefix, i, FieldName(f), f.GetValue(), f)
	}
}

// prepareInsertValues builds column names, SQL placeholder expressions, and parameter values for batch inserts.
func prepareInsertValues(conn *DBConnection, fields []Field, cacheLang string) (string, string, []any) {
	var cols strings.Builder
	cols.Grow(len(fields) * 14)
	var qs strings.Builder
	qs.Grow(len(fields) * 3)
	info := make([]any, 0, len(fields))
	isSQLite := conn != nil && conn.IsSQLite

	for i, f := range fields {
		if i > 0 {
			cols.WriteString(", ")
			qs.WriteByte(',')
		}

		switch s := f.(type) {
		case CacheField:
			qs.WriteByte('?')
			cols.WriteString(QuoteIdent(conn, s.CacheColumnName(cacheLang)))
			info = append(info, f.GetValue())
		case PointFieldI:
			pt := s.GetPointValue()
			cols.WriteString(QuoteIdent(conn, FieldName(f)))
			if isSQLite {
				qs.WriteByte('?')
				info = append(info, fmt.Sprintf(`{"x":%g,"y":%g}`, pt.X, pt.Y))
			} else {
				qs.WriteString("ST_GeomFromText(?)")
				info = append(info, fmt.Sprintf("POINT(%f %f)", pt.X, pt.Y))
			}
		default:
			cols.WriteString(QuoteIdent(conn, FieldName(f)))
			qs.WriteByte('?')
			info = append(info, f.GetValue())
		}
	}

	return cols.String(), qs.String(), info
}

// insertNew builds and executes an INSERT (or upsert when shouldUpdate is true) statement for a single database item.
func insertNew(conn *DBConnection, item DBItemI, tableName string, fields []Field, hasAutoPK bool, idAsStr bool, shouldLog bool, cacheLang string, shouldUpdate bool, tx *sql.Tx) error {
	return insertNewContext(context.Background(), conn, item, tableName, fields, hasAutoPK, idAsStr, shouldLog, cacheLang, shouldUpdate, tx)
}

func insertNewContext(ctx context.Context, conn *DBConnection, item DBItemI, tableName string, fields []Field, hasAutoPK bool, idAsStr bool, shouldLog bool, cacheLang string, shouldUpdate bool, tx *sql.Tx) error {
	if ctx == nil {
		ctx = context.Background()
	}

	dbTable := DBTableName(conn, tableName)
	isSQLite := conn != nil && conn.IsSQLite

	var cols strings.Builder
	cols.Grow(24 + len(dbTable) + len(fields)*16)
	cols.WriteString("INSERT INTO ")
	cols.WriteString(dbTable)
	cols.WriteString(" (")

	var qs strings.Builder
	qs.Grow(len(fields) * 3)

	info := make([]any, 0, len(fields))

	DumpFields(conn, "achwl", fields)

	first := true
	for _, f := range fields {
		if f == item.PrimaryField() && hasAutoPK {
			continue
		}

		if !first {
			cols.WriteString(", ")
			qs.WriteByte(',')
		}
		first = false

		switch s := f.(type) {
		case CacheField:
			qs.WriteByte('?')
			cols.WriteString(QuoteIdent(conn, s.CacheColumnName(cacheLang)))
			info = append(info, f.ValuePtr())

		case PointFieldI:
			pt := s.GetPointValue()
			cols.WriteString(QuoteIdent(conn, FieldName(f)))
			if isSQLite {
				qs.WriteByte('?')
				info = append(info, fmt.Sprintf(`{"x":%g,"y":%g}`, pt.X, pt.Y))
			} else {
				qs.WriteString("ST_GeomFromText(?)")
				info = append(info, fmt.Sprintf("POINT(%f %f)", pt.X, pt.Y))
			}
		case ForeignKeyFieldI:
			cols.WriteString(QuoteIdent(conn, FieldName(f)))
			qs.WriteByte('?')
			if idAsStr {
				info = append(info, fmt.Sprint(f.ValuePtr()))
			} else {
				info = append(info, f.ValuePtr())
			}
		default:
			cols.WriteString(QuoteIdent(conn, FieldName(f)))
			info = append(info, f.ValuePtr())
			qs.WriteByte('?')
		}
	}

	if len(info) == 0 {
		return errors.New("kalmwnh nshth")
	}

	conn.SQLLog().Println(info...)

	values := info

	cols.WriteString(") VALUES (")
	cols.WriteString(qs.String())
	cols.WriteByte(')')

	if shouldUpdate {
		primaryKeyName := QuoteIdent(conn, FieldName(item.PrimaryField()))
		updateSQL, updateValues := buildUpdateSQL(conn, fields)
		values = append(values, updateValues...)
		if isSQLite {
			cols.WriteString(" ON CONFLICT(")
			cols.WriteString(primaryKeyName)
			cols.WriteString(") DO UPDATE SET ")
			cols.WriteString(updateSQL)
		} else {
			cols.WriteString(" ON DUPLICATE KEY UPDATE ")
			cols.WriteString(updateSQL)
		}
	}

	query := cols.String()

	conn.SQLLog().Println(conn.DBName, query)

	res, err := conn.executor(tx).ExecContext(ctx, query, values...)
	if err != nil {
		conn.ErrLog().Println(err.Error())
		return err
	}

	item.GetDBItemBase().Conn = conn
	item.GetDBItemBase().Table = tableName

	err = assignInsertedID(item, res)
	if err != nil {
		conn.ErrLog().Println(err.Error())
		return err
	}
	return nil
}

// mcon_log_krh reports whether mutation audit logging is enabled for mcon.
func shouldLogConn(conn *DBConnection) bool {
	return false
}

// json_krh marshals v to JSON bytes, logging any marshaling error.
func toJSON(v any) []byte {
	jsonResult, err := json.Marshal(v)
	if err != nil {
	}

	return jsonResult
}

// Str_ID converts a PrimaryFieldType key to its string representation.
func FormatPrimaryKey(g PrimaryFieldType) string {
	return fmt.Sprintf("%v", g)
}

// Fld_lh_str constructs a new Field pointer of type b and initializes it from string s.
func FieldFromString[a any, b interface {
	*a
	Field
}](s string) b {
	fld := b(new(a))
	fld.SetStringValue(s)
	return fld
}

// Lwmrny_ID constructs a PrimaryField populated from string s.
func ParsePrimaryField(s string) PrimaryField {
	fld := PrimaryField{}
	fld.SetStringValue(s)
	return fld
}

// Lwmrny_ID1 parses string s into a PrimaryFieldType value.
func ParsePrimaryKey(s string) PrimaryFieldType {
	fld := PrimaryField{}
	fld.SetStringValue(s)
	return fld.Value
}

// Nwe_gne_th_warwh converts a numeric string key into a 16-byte ULID by big-endian encoding the uint64 value in the lower 8 bytes.
func ParseULID(id string) ulid.ULID {
	num, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
	}

	// 2. Create a 16-byte array (initialized with zeros)
	bin := make([]byte, 16)

	// 3. Put the integer at the right end (Big Endian)
	// We use index 8 because a uint64 is 8 bytes. 16 - 8 = 8.
	binary.BigEndian.PutUint64(bin[8:], num)

	// hexForm := hex.EncodeToString([]byte(ID))

	// if len(hexForm) < 32 {
	// 	hexForm = strings.Repeat("0", 32-len(hexForm)) + hexForm
	// }

	// bin, err = hex.DecodeString(hexForm)
	// if err != nil {
	// 	conn.ErrLog().Println("Wrong hex", err)
	// }

	a := ulid.ULID{}
	err = a.UnmarshalBinary(bin)
	if err != nil {
	}
	return a
}

// NwyWachwh4 inserts a database item into the specified table name, optionally generating a primary key.
func InsertTable(conn *DBConnection, item DBItemI, tableName string, hasAutoPK bool) error {

	return InsertNew6(conn, item, tableName, GetInsertFields(item), hasAutoPK, false, nil)
}

// Achwl_brkhe_ra returns the fields to insert for twky and initializes empty key fields to zero values.
func GetInsertFields(item DBItemI) []Field {
	fields := []Field{}

	hasInsertFields, ok := item.(interface{ AchwlBrkhe() []Field })
	if ok {
		fields = hasInsertFields.AchwlBrkhe()
	} else {
		fields = GetItemFields(item)

	}

	setZeroValues(fields)

	return fields
}

// Select3 creates a new typed Select query builder for model TwkyDwl on mcon.
func Select3[TwkyDwl any, TwkyDwlPtr interface {
	*TwkyDwl
	DBItemI
}](conn *DBConnection) *Select[TwkyDwl, TwkyDwlPtr] {
	return Select5[TwkyDwl, TwkyDwlPtr, Field](conn)
}

// NewSelectBasic creates a non-generic *SelectBasic query builder for tmplt.
func NewSelectBasic(conn *DBConnection, tmplt DBItemI) *SelectBasic {
	return &SelectBasic{
		Table:        TableName(tmplt),
		Limit:        100,
		DBConnection: conn,
		Lang:         "en",
		baseTmplt:    tmplt,
	}
}

// Select5 creates a new typed Select query builder for model T on mcon.
func Select5[T any, TP interface {
	*T
	DBItemI
}, FDwl Field](conn *DBConnection) *Select[T, TP] {
	tbl := TP(new(T))

	tableName := TableName(tbl)
	//strings.TrimPrefix(strings.ToLower(reflect.TypeOf(Table).Elem().Name()), "*")

	return &Select[T, TP]{SelectBasic: SelectBasic{
		Table:        tableName,
		Limit:        100,
		DBConnection: conn,
		Lang:         "en",
		baseTmplt:    tbl,
	}}
}

// Takl4 creates a Select query builder deriving the table name via reflection from twky.
func Select4[T any, TP interface {
	*T
	DBItemI
}](item T, dbConn *DBConnection) *Select[T, TP] {
	tableName := strings.TrimPrefix(strings.ToLower(reflect.TypeOf(item).Elem().Name()), "*")

	return &Select[T, TP]{SelectBasic: SelectBasic{
		Table:        tableName,
		Limit:        100,
		DBConnection: dbConn,
		Lang:         "en",
		baseTmplt:    TP(&item),
	}}
}

// Delete deletes the database record item using its stored DBConnection.
func Delete[TwkyDwl DBItemI](item TwkyDwl) error {
	return Delete1(item.GetDBItemBase().Conn, item, true)
}

// Delete1 deletes item from conn by its primary key, optionally logging the deletion.
func Delete1(conn *DBConnection, item DBItemI, shouldLog bool) error {
	return DeleteTx(conn, item, nil)
}

// DeleteTx deletes item from conn by its primary key within tx (if non-nil).
func DeleteTx(conn *DBConnection, item DBItemI, tx *sql.Tx) error {
	return DeleteTxContext(context.Background(), conn, item, tx)
}

// DeleteTxContext deletes item from conn by its primary key within tx (if non-nil) using ctx.
func DeleteTxContext(ctx context.Context, conn *DBConnection, item DBItemI, tx *sql.Tx) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE %s = ?",
		DBTableName(conn, item.GetDBItemBase().Table),
		QuoteIdent(conn, FieldName(item.PrimaryField())),
	)

	return conn.ExecQueryTxContext(ctx, query, []any{item.GetID()}, tx)
}

// Update persists updates to the specified fields (fldwnh) of twky.
func Update[T DBItemI](item T, fields ...Field) error {

	return Update1(item, func(T) []Field {
		return fields
	})
}

// Update1 persists updates to the fields returned by bdlwl_fldwnh_chargy on twky.
func Update1[TwkyDwl DBItemI](item TwkyDwl, fieldsFn func(TwkyDwl) []Field) error {
	return Update3(item, fieldsFn, nil)
}

// Update3 persists updates to the fields returned by bdlwl_fldwnh_chargy on twky within transaction tx.
func Update3[TwkyDwl DBItemI](item TwkyDwl, fieldsFn func(TwkyDwl) []Field, tx *sql.Tx) error {
	return Update4(item, fieldsFn, tx, true, false)
}

// buildUpdateSQL builds the comma-separated SET clause and parameter slice for updating fields.
func buildUpdateSQL(conn *DBConnection, fields []Field) (string, []any) {
	var updateSQL strings.Builder
	updateSQL.Grow(len(fields) * 16)
	isSQLite := conn != nil && conn.IsSQLite

	values := make([]any, 0, len(fields))
	first := true
	for _, fld := range fields {
		colName := FieldName(fld)
		switch s := fld.(type) {
		case PointFieldI:
			pt := s.GetPointValue()
			if !first {
				updateSQL.WriteString(", ")
			}
			first = false
			updateSQL.WriteString(QuoteIdent(conn, colName))
			if isSQLite {
				updateSQL.WriteString("=?")
				values = append(values, fmt.Sprintf(`{"x":%g,"y":%g}`, pt.X, pt.Y))
			} else {
				updateSQL.WriteString("=ST_GeomFromText(?)")
				values = append(values, fmt.Sprintf("POINT(%.4f %.4f)", pt.X, pt.Y))
			}
		default:
			if colName != "" {
				if !first {
					updateSQL.WriteString(", ")
				}
				first = false
				// use ValuePtr to avoid extra heap allocation as fld is already a pointer
				values = append(values, fld.ValuePtr())
				updateSQL.WriteString(QuoteIdent(conn, colName))
				updateSQL.WriteString("=?")
			}
		}
	}

	return updateSQL.String(), values
}

// Update4 updates the selected fields and UpdatedAt timestamp on item, optionally within tx, with logging and optimistic timestamp checking.
func Update4[TwkyDwl DBItemI](item TwkyDwl, fieldsFn func(TwkyDwl) []Field, tx *sql.Tx, shouldLog bool, updateTimestamp bool) error {
	return update4Core(context.Background(), item, fieldsFn(item), tx, shouldLog, updateTimestamp)
}

// UpdateContext persists updates to the specified fields of item using ctx.
func UpdateContext[T DBItemI](ctx context.Context, item T, tx *sql.Tx, fields ...Field) error {
	return update4Core(ctx, item, fields, tx, true, false)
}

func update4Core(ctx context.Context, item DBItemI, fields []Field, tx *sql.Tx, shouldLog bool, updateTimestamp bool) error {
	conn := item.GetDBItemBase().Conn
	prevUpdatedAt := item.GetDBItemBase().UpdatedAt.Value

	item.GetDBItemBase().UpdatedAt.Value = nowUTC()

	fields = append(fields, &item.GetDBItemBase().UpdatedAt)

	updateSQL, values := buildUpdateSQL(conn, fields)
	for _, fld := range fields {
		colName := FieldName(fld)
		if colName == "" {
			conn.ErrLog().Println("Empty name for field ", FieldNameReflect(fld))
		}
		conn.SQLLog().Println("updating field ", colName, " = ", fld.GetValue())
	}

	values = append(values, item.GetDBItemBase().ID.Value)

	conn.SQLLog().Println("values = ", values)

	query := "UPDATE " + DBTableName(conn, item.GetDBItemBase().Table) + " SET " + updateSQL + " WHERE " + QuoteIdent(conn, FieldName(item.PrimaryField())) + "=?"
	if updateTimestamp {
		query += " AND " + QuoteIdent(conn, FieldName(&item.GetDBItemBase().UpdatedAt)) + " = ?"
		values = append(values, prevUpdatedAt)
	}

	err := conn.ExecQueryTxContext(ctx, query, values, tx)
	if err != nil {
		conn.ErrLog().Println(err, "sql=", query)
		return err
	}

	return nil
}

// UpdateSelect executes a bulk UPDATE on all rows matching sel's WHERE conditions, setting updateFields.
func UpdateSelect(sel SelectI, updateFields []Field) error {
	_, err := UpdateSelectRowsAffected(sel, updateFields)
	return err
}

// UpdateSelectRowsAffected executes a bulk UPDATE on all rows matching sel's WHERE conditions and returns the number of affected rows.
func UpdateSelectRowsAffected(sel SelectI, updateFields []Field) (int64, error) {
	base := sel.GetSelectBasic()
	whereSQL, whereVals := buildWhereSQL(sel)

	updateSQL, updateVals := buildUpdateSQL(base.DBConnection, updateFields)

	query := fmt.Sprintf("UPDATE %s SET %s %s",
		DBTableName(base.DBConnection, base.Table),
		updateSQL,
		whereSQL,
	)

	values := append(updateVals, whereVals...)
	res, err := base.DBConnection.ExecQueryTxContextResult(base.queryContext(), query, values, base.Tx)
	if err != nil {
		base.DBConnection.ErrLog().Println(err, "sql=", query)
		return 0, err
	}

	return res.RowsAffected()
}

// DeleteQuery executes a bulk DELETE on all rows matching sel's WHERE conditions.
func DeleteQuery(sel SelectI) error {
	base := sel.GetSelectBasic()
	whereSQL, whereVals := buildWhereSQL(sel)

	query := fmt.Sprintf("DELETE FROM %s %s",
		DBTableName(base.DBConnection, base.Table),
		whereSQL,
	)

	err := base.DBConnection.ExecQueryTxContext(base.queryContext(), query, whereVals, base.Tx)
	if err != nil {
		base.DBConnection.ErrLog().Println(err, "sql=", query)
		return err
	}

	return nil
}

// AggregateType represents an SQL aggregate or date-extraction function applied to a field.
type AggregateType string

// Supported SQL aggregate and date-part function names.
const (
	AggSum   AggregateType = "SUM"
	AggCount AggregateType = "COUNT"
	AggYear  AggregateType = "YEAR"
	AggMonth AggregateType = "MONTH"
	AggDate  AggregateType = "DATE"
)

// IwzaiFldInterface is implemented by fields wrapped with an SQL aggregate or date function.
type AggregateFieldI interface {
	GetField() Field
	GetType() AggregateType
}

// AggregateField wraps a Field with an AggregateType function (e.g., SUM, COUNT, YEAR).
type AggregateField[f Field] struct {
	Type  AggregateType
	Field f
}

// Brkhh_ra returns the underlying Field wrapped by the AggregateField.
func (i *AggregateField[f]) GetField() Field {
	return i.Field
}

// GetType returns the AggregateType applied to the field.
func (i *AggregateField[f]) GetType() AggregateType {
	return i.Type
}

// DwlRa returns the AggregateType applied to the field.
//
// Deprecated: Use GetType instead.
func (i *AggregateField[f]) DwlRa() AggregateType {
	return i.Type
}

// StrCompare compares two values by formatting both with fmt.Sprint.
func StrCompare[T comparable, B comparable](a T, b B) bool {
	aStr := fmt.Sprint(a)
	bStr := fmt.Sprint(b)
	return aStr == bStr
}

// CreateDB creates a new database/schema named dbName on conn.
func CreateDB(conn *DBConnection, dbName string) error {
	_, err := conn.SQLDB.Exec(fmt.Sprintf("CREATE DATABASE %s", QuoteIdent(conn, dbName)))
	if err != nil {
		conn.ErrLog().Println(err)
		return err
	}

	return nil
}

func appendInsertFieldValue(isSQLite bool, dst []any, f Field) []any {
	if ptFld, ok := f.(PointFieldI); ok {
		pt := ptFld.GetPointValue()
		if isSQLite {
			return append(dst, fmt.Sprintf(`{"x":%g,"y":%g}`, pt.X, pt.Y))
		}
		return append(dst, fmt.Sprintf("POINT(%f %f)", pt.X, pt.Y))
	}
	return append(dst, f.GetValue())
}

// insertNewMany performs a multi-row batch INSERT for items using the fields returned by fieldsFn.
func insertNewMany[AP DBItemI](conn *DBConnection, items []AP, fieldsFn func(AP) []Field, addDefaultFields bool, cacheLang string, tx *sql.Tx) error {
	return insertNewManyCore(context.Background(), conn, ItemsToBaseSlice(items), func(d DBItemI) []Field {
		return fieldsFn(d.(AP))
	}, addDefaultFields, cacheLang, tx)
}

func insertNewManyCore(ctx context.Context, conn *DBConnection, items []DBItemI, fieldsFn func(DBItemI) []Field, addDefaultFields bool, cacheLang string, tx *sql.Tx) error {
	if len(items) == 0 {
		return errors.New("twki nshth")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	firstItem := items[0]
	tableName := TableName(firstItem)
	tbl := DBTableName(conn, tableName)
	isSQLite := conn != nil && conn.IsSQLite

	firstFields := fieldsFn(firstItem)
	if addDefaultFields {
		assignNewPrimaryKey(firstItem)
		firstFields = append(firstFields, firstItem.PrimaryField())
		firstFields = append(firstFields, firstItem.DefaultInsertFields()...)
	}

	cols, qs, firstInfo := prepareInsertValues(conn, firstFields, cacheLang)
	numCols := len(firstInfo)
	if numCols == 0 {
		return errors.New("kalmwnh nshth")
	}

	maxParams := 30000
	if isSQLite {
		maxParams = 900
	}
	chunkSize := maxParams / numCols
	if chunkSize < 1 {
		chunkSize = 1
	}

	exec := conn.executor(tx)

	for start := 0; start < len(items); start += chunkSize {
		end := start + chunkSize
		if end > len(items) {
			end = len(items)
		}
		chunk := items[start:end]

		var qb strings.Builder
		qb.Grow(22 + len(tbl) + len(cols) + len(chunk)*(len(qs)+3))
		qb.WriteString("INSERT INTO ")
		qb.WriteString(tbl)
		qb.WriteString(" (")
		qb.WriteString(cols)
		qb.WriteString(") VALUES ")

		allData := make([]any, 0, numCols*len(chunk))

		for i, v := range chunk {
			if i > 0 {
				qb.WriteByte(',')
			}
			qb.WriteByte('(')
			qb.WriteString(qs)
			qb.WriteByte(')')

			if start == 0 && i == 0 {
				allData = append(allData, firstInfo...)
				continue
			}

			fields := fieldsFn(v)
			for _, f := range fields {
				allData = appendInsertFieldValue(isSQLite, allData, f)
			}
			if addDefaultFields {
				assignNewPrimaryKey(v)
				allData = appendInsertFieldValue(isSQLite, allData, v.PrimaryField())
				for _, f := range v.DefaultInsertFields() {
					allData = appendInsertFieldValue(isSQLite, allData, f)
				}
			}
		}

		query := qb.String()
		conn.SQLLog().Println(conn.DBName, query)
		conn.SQLLog().Println(allData...)

		if _, err := exec.ExecContext(ctx, query, allData...); err != nil {
			conn.ErrLog().Println(err.Error())
			return err
		}
	}

	for _, v := range items {
		v.GetDBItemBase().Conn = conn
		v.GetDBItemBase().Table = tableName
	}

	return nil
}

// InsertNewMany batch-inserts twki, generating a fresh ULID primary key and appending default insert fields for each item.
func InsertNewMany[AP DBItemI](conn *DBConnection, items []AP, fieldsFn func(AP) []Field, cacheLang string, tx *sql.Tx) error {
	return insertNewMany(conn, items, fieldsFn, true, cacheLang, tx)
}

// InsertNewManhHasIDs batch-inserts twki whose items already include their primary keys in fldwnh_chrgy.
func InsertNewManyHasIDs[AP DBItemI](conn *DBConnection, items []AP, fieldsFn func(AP) []Field, cacheLang string, tx *sql.Tx) error {
	return insertNewMany(conn, items, fieldsFn, false, cacheLang, tx)
}

// DeleteTable drops the specified table from mcon.
func DeleteTable(conn *DBConnection, tableName string) error {
	return conn.RunQuery(fmt.Sprintf("DROP TABLE %s", DBTableName(conn, tableName)), []any{})
}
