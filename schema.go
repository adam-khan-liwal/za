package za

import (
	"database/sql"
	"fmt"
	"reflect"
	"strings"
	"sync"
)

// QuoteIdent quotes a SQL identifier using dialect-appropriate quotes (" for SQLite, ` for MySQL).
func QuoteIdent(conn *DBConnection, ident string) string {
	if ident == "" {
		return ""
	}
	if conn != nil && conn.IsSQLite {
		return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
	}
	return "`" + strings.ReplaceAll(ident, "`", "``") + "`"
}

type sqlTypeCacheKey struct {
	typ      reflect.Type
	isSQLite bool
}

var baseFieldSQLTypeCache sync.Map // map[sqlTypeCacheKey]string

// kalm_tlwal_arzsht_ra returns the default SQL literal expression for a column of SQL type fld_dwl.
func defaultColumnValue(fldType string) string {

	defaultVal := "''"

	if strings.Contains(fldType, "INT") ||
		strings.Contains(fldType, "INTEGER") ||
		strings.Contains(fldType, "TINYINT") {
		defaultVal = "0"
	}

	// if strings.Contains(fld_dwl, "PRIMARY") {
	// 	tlwal_arzsht = ""
	// }

	if strings.Contains(fldType, "DECIMAL") {
		defaultVal = "0"
	}

	if strings.Contains(fldType, "BINARY") {
		defaultVal = "'0'"
	}

	if fldType == "TIMESTAMP" {
		defaultVal = "CURRENT_TIMESTAMP"
	}
	if fldType == "DATETIME" {
		defaultVal = "'0000-00-00 00:00:00'"
	}

	if fldType == "DATETIME(3)" {
		defaultVal = "'0000-00-00 00:00:00.000'"
	}

	if fldType == "DATE" {
		defaultVal = "'0000-00-00'"
	}
	if fldType == "TIME" {
		defaultVal = "'00:00:00'"
	}

	if fldType == "POINT" {
		defaultVal = "ST_PointFromText('POINT(0 0)')"
	}

	// sqlite lparh
	if fldType == "BLOB" {
		defaultVal = "(zeroblob(16))" // "X'00000000000000000000000000000000'"
	}

	// mysql lparh
	if fldType == "BINARY" {
		defaultVal = "0x0"
	}

	return defaultVal
}

// KalmDwlI is implemented by fields that return full column definition metadata (DBKalmDwl).
type ColumnTypeI interface {
	ColumnType(*DBConnection) DBColumnType
}

// BaseFieldSQLType resolves the SQL column type for a field, checking HasSQLType first and then unwrapping embedded base field types.
func BaseFieldSQLType(f any, conn *DBConnection) string {
	if f == nil {
		return ""
	}
	if d, ok := f.(HasSQLType); ok {
		return d.SQLType(conn)
	}
	isSQLite := conn != nil && conn.IsSQLite
	cacheKey := sqlTypeCacheKey{typ: reflect.TypeOf(f), isSQLite: isSQLite}
	if cached, ok := baseFieldSQLTypeCache.Load(cacheKey); ok {
		return cached.(string)
	}
	typ := resolveBaseFieldSQLType(f, conn)
	if typ != "" {
		baseFieldSQLTypeCache.Store(cacheKey, typ)
	}
	return typ
}

func resolveBaseFieldSQLType(f any, conn *DBConnection) string {
	if f == nil {
		return ""
	}
	if d, ok := f.(HasSQLType); ok {
		return d.SQLType(conn)
	}
	switch f.(type) {
	case *ULIDStrField:
		if conn.IsSQLite {
			return "TEXT"
		}
		return "VARCHAR(27) CHARACTER SET ascii COLLATE ascii_bin"
	case *ULIDField:
		if conn.IsSQLite {
			return "BLOB"
		}
		return "BINARY(16)"
	case *Byte16:
		return "BINARY(16)"
	case *TextFieldVarchar10:
		return "Varchar(10)"
	case *TextFieldVarchar100:
		return "Varchar(100)"
	case *TextFieldVarchar25:
		return "Varchar(256)"
	case *TextField:
		return "Text"
	case *TimeField:
		return "TIME"
	case *TimestampField:
		return "TIMESTAMP"
	case *DateField:
		if conn.IsSQLite {
			return "TEXT"
		}
		return "DATE"
	case *DatetimeField:
		if conn.IsSQLite {
			return "TEXT"
		}
		return "DATETIME"
	case *DatetimeMilliField:
		if conn.IsSQLite {
			return "TEXT"
		}
		return "DATETIME(3)"
	case *PointField:
		if conn.IsSQLite {
			return "TEXT"
		}
		return "POINT"
	case *IntegerField:
		return "INTEGER"
	case *TinyIntField:
		return "TINYINT"
	case *DecimalField:
		return "DECIMAL(10,2)"
	case *MoneyAmountField:
		return "DECIMAL(19,4)"
	}

	rv := reflect.ValueOf(f)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			rv = reflect.New(rv.Type().Elem())
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return ""
	}
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		sf := rt.Field(i)
		if !sf.Anonymous {
			continue
		}
		fv := rv.Field(i)
		var next any
		if !fv.CanInterface() {
			if fv.Kind() == reflect.Ptr {
				next = reflect.Zero(fv.Type()).Interface()
			} else {
				next = reflect.New(fv.Type()).Interface()
			}
		} else if fv.Kind() == reflect.Ptr {
			next = fv.Interface()
		} else if fv.CanAddr() {
			next = fv.Addr().Interface()
		} else {
			next = fv.Interface()
		}
		if typ := resolveBaseFieldSQLType(next, conn); typ != "" {
			return typ
		}
	}
	return ""
}

// Achwl_fld_dwl_ra returns the SQL column type for f, appending "PRIMARY KEY" when f implements IsPrimaryField.
func GetInsertFieldSQLType(f Field, conn *DBConnection) string {
	typ := BaseFieldSQLType(f, conn)
	_, ok := f.(IsPrimaryField)
	if ok {
		typ += " PRIMARY KEY"
	}

	return typ
}

// Fld_dwl_ra returns the SQL column type for f, appending AUTOINCREMENT/AUTO_INCREMENT for integer primary keys.
func GetFieldSQLType(f Field, conn *DBConnection) string {
	typ := BaseFieldSQLType(f, conn)
	_, ok := f.(interface {
		IntFieldI
		IsPrimaryField
	})
	if ok {
		if conn.IsSQLite {
			typ += " AUTOINCREMENT"
		} else {
			typ += " AUTO_INCREMENT"
		}
	}

	return typ
}

// Kalm_tlwal_arzsht_ra returns the SQL default value expression for field f on mcon.
func GetColumnDefaultValue(conn *DBConnection, f Field) string {

	_, ok := f.(IsPrimaryField)
	if ok {
		return ""
	}

	KalmDwlILri, ok := f.(ColumnTypeI)
	if ok {
		return KalmDwlILri.ColumnType(conn).DefaultValue
	}

	switch f.(type) {
	case *ULIDStrField:
		return "'0'"
	}

	return defaultColumnValue(GetFieldSQLType(f, conn))
}

// kalm_achwl_sql_jwrkrh1 formats a column definition fragment ("<name> <type> NOT NULL [DEFAULT <val>]").
func buildAddColumnSQL1(colName string, colType string, defaultVal string) string {

	if defaultVal != "" {
		defaultVal = "DEFAULT " + defaultVal
	}

	fieldsSql := fmt.Sprintf("%s %s NOT NULL %s", strings.ToLower(colName), colType, defaultVal)

	return fieldsSql
}

// kalm_achwl_sql_jwrkrh2 formats a column definition fragment from a DBKalmDwl descriptor.
func buildAddColumnSQL2(colName string, typ DBColumnType) string {

	return buildAddColumnSQL1(colName, typ.Type, typ.DefaultValue)
}

// TableKalmWachwh2 ensures column(s) for fld (including per-language CacheFld columns) exist on tableName.
func AddTableColumnField(conn *DBConnection, tableName string, fld Field) error {
	s, ok := fld.(CacheField)
	if ok {
		for _, v := range conn.CacheLangs {
			err := conn.AddTableColumn(tableName, s.CacheColumnName(v), GetFieldSQLType(s, conn), GetColumnDefaultValue(conn, s))
			if err != nil {
				return err
			}
		}
	} else {
		err := conn.AddTableColumn(tableName, FieldName(fld), GetFieldSQLType(fld, conn), GetColumnDefaultValue(conn, fld))
		if err != nil {
			return err
		}
	}
	return nil
}

// TableShth reports whether tableName already exists in the SQLite or MySQL database.
func TableExists(conn *DBConnection, tableName string) (bool, error) {

	var count int

	var err error
	if conn.IsSQLite {
		sqlite_query := "SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?"
		err = conn.SQLDB.QueryRow(sqlite_query, tableName).Scan(&count)
	} else {
		err = conn.SQLDB.QueryRow("SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_NAME = ? AND TABLE_TYPE = ? AND TABLE_SCHEMA = ?", tableName, "BASE TABLE", conn.DBName).Scan(&count)
	}
	if err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}

	return false, nil
}

// fld_nwmwnh_ra extracts the SQL column name for each Field in fldwnh.
func getFieldNames(fields []Field) []string {
	colNames := make([]string, 0, len(fields))
	for _, v := range fields {
		colNames = append(colNames, FieldName(v))
	}

	return colNames
}

// TableJwrkrhWrstar creates or updates the table for twky and recursively does the same for all joined child tables.
func CreateTableFromItem(conn *DBConnection, item DBItemI) error {

	err := conn.CreateOrUpdateTable(TableName(item), item)
	if err != nil {
		return err
	}

	join := item.TableJoin()
	for _, v := range join {
		childItem := v.GetItem()
		err := CreateTableFromItem(conn, childItem)
		if err != nil {
			return err
		}
	}

	return nil
}

// TableJwrkrh creates or updates the table for model type Table_dwl on mcon.
func CreateTable[T any, PT interface {
	*T
	DBItemI
}](conn *DBConnection) error {
	item := PT(new(T))
	err := conn.CreateOrUpdateTable(TableName(item), item)
	if err != nil {
		return err
	}

	return nil
}

// ColumnInfo holds column metadata queried from INFORMATION_SCHEMA.COLUMNS.
type ColumnInfo struct {
	Name       string
	DataType   string
	IsNullable string
}

// GetTableColumns returns column metadata for table in schema from INFORMATION_SCHEMA.COLUMNS.
func GetTableColumns(db *sql.DB, schema, table string) ([]ColumnInfo, error) {
	const q = `
        SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE
        FROM INFORMATION_SCHEMA.COLUMNS
        WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
        ORDER BY ORDINAL_POSITION
    `
	rows, err := db.Query(q, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cols []ColumnInfo
	for rows.Next() {
		var c ColumnInfo
		if err := rows.Scan(&c.Name, &c.DataType, &c.IsNullable); err != nil {
			return nil, err
		}
		cols = append(cols, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return cols, nil
}

// TableInfo holds a table name queried from information_schema.tables.
type TableInfo struct {
	Name string
}

// GetAllTables returns all base tables in schema ordered by table name.
func GetAllTables(db *sql.DB, schema string) ([]TableInfo, error) {
	const q = `
        SELECT table_name
        FROM information_schema.tables
        WHERE table_schema = ?
          AND table_type = 'BASE TABLE'
        ORDER BY table_name
    `
	rows, err := db.Query(q, schema)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []TableInfo
	for rows.Next() {
		var t TableInfo
		if err := rows.Scan(&t.Name); err != nil {
			return nil, err
		}
		tables = append(tables, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tables, nil
}

// TruncateTable empties all rows from tableName (DELETE FROM on SQLite, TRUNCATE TABLE on MySQL).
func TruncateTable(conn *DBConnection, tableName string) error {
	if conn.IsSQLite {
		return conn.RunQuery(fmt.Sprintf("DELETE FROM %s", DBTableName(conn, tableName)), nil)
	}
	return conn.RunQuery(fmt.Sprintf("TRUNCATE TABLE %s", DBTableName(conn, tableName)), nil)
}

// IndexDwl specifies the SQL index kind (standard, fulltext, or unique).
type IndexType string

// Index defines a database index's name, type, and indexed fields.
type Index struct {
	Name    string
	Type    IndexType
	Columns []Field
}

// IndexLri is implemented by models that declare custom database indexes.
type HasIndexes interface {
	TableIndexes(conn *DBConnection) []Index
}

// index_sql_jwrkrh formats a MySQL index definition clause.
func buildIndexSQL(indexName string, indexType IndexType, indexCols []string) string {
	sql := fmt.Sprintf("%s `%s` (%s)", indexType, indexName, strings.Join(indexCols, ","))
	return sql
}

// index_sqllite_jwrkrh formats an index definition clause for SQLite.
func buildSQLiteIndexSQL(indexName string, indexType IndexType, indexCols []string) string {
	sql := fmt.Sprintf("%s `%s` (%s)", indexType, indexName, strings.Join(indexCols, ","))
	return sql
}

// CreateIndex creates an index on table tbl idempotently using CREATE [UNIQUE] INDEX IF NOT EXISTS (SQLite) or ALTER TABLE ADD (MySQL).
func CreateIndex(conn *DBConnection, tbl, indexName string, indexType IndexType, indexCols []string) error {
	if conn.IsSQLite {
		if indexType == FULLTEXT {
			return nil
		}
		quotedCols := make([]string, len(indexCols))
		for i, c := range indexCols {
			quotedCols[i] = QuoteIdent(conn, c)
		}
		uniqueKw := ""
		if indexType == UNIQ {
			uniqueKw = "UNIQUE "
		}
		query := fmt.Sprintf("CREATE %sINDEX IF NOT EXISTS %s ON %s(%s)", uniqueKw, QuoteIdent(conn, indexName), DBTableName(conn, tbl), strings.Join(quotedCols, ","))
		return conn.RunQuery(query, nil)
	}

	var count int
	err := conn.SQLDB.QueryRow(
		"SELECT COUNT(*) FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? AND INDEX_NAME = ?",
		conn.DBName, tbl, indexName,
	).Scan(&count)
	if err == nil && count > 0 {
		return nil
	}

	indexSQL := buildIndexSQL(indexName, indexType, indexCols)
	query := fmt.Sprintf("ALTER TABLE %s ADD %s", DBTableName(conn, tbl), indexSQL)
	return conn.RunQuery(query, nil)
}
