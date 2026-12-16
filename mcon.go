package za

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode"
)

// ErrNotFound is returned when a query expecting a record finds no matching row.
var ErrNotFound = errors.New("record not found")

// sqlExecutor is satisfied by both *sql.DB and *sql.Tx.
type sqlExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Sql_db holds a package-level default *sql.DB handle.
var SQLDB *sql.DB

// MconI is implemented by types that provide access to a *DBConnection.
type ConnectionI interface {
	GetConn() *DBConnection
}

// Database connection role constants identifying the purpose of a DBConnection.
const (
	DBTypeMain = iota
	DBTypeWork
	DBTypeSync
	DBTypeDelete
)

// DBConnection wraps a *sql.DB handle along with database name, dialect flags, localization cache languages, and mutation hooks.
type DBConnection struct {
	SQLDB      *sql.DB
	DBName     string
	QueryCount int64

	CacheLangs []string

	IsSQLite bool

	DBType int

	Logger  Logger
	Loggers Loggers
}

// GetQueryCount atomically returns the number of executed SELECT queries on conn.
func (conn *DBConnection) GetQueryCount() int64 {
	return atomic.LoadInt64(&conn.QueryCount)
}

func (conn *DBConnection) incQueryCount() {
	atomic.AddInt64(&conn.QueryCount, 1)
}

func (conn *DBConnection) executor(tx *sql.Tx) sqlExecutor {
	if tx != nil {
		return tx
	}
	return conn.SQLDB
}

// WithTx executes fn inside a SQL transaction, rolling back on error or panic and committing on success.
func (conn *DBConnection) WithTx(ctx context.Context, fn func(tx *sql.Tx) error) (err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	tx, err := conn.SQLDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		} else if err != nil {
			_ = tx.Rollback()
		}
	}()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// ErrLog returns the configured error logger for conn, falling back to conn.Logger or a no-op logger.
func (conn *DBConnection) ErrLog() Logger {
	if conn == nil {
		return noopLog
	}
	if conn.Loggers.Error != nil {
		return conn.Loggers.Error
	}
	if conn.Logger != nil {
		return conn.Logger
	}
	return noopLog
}

// DebugLog returns the configured debug logger for conn, or a no-op logger if unset.
func (conn *DBConnection) DebugLog() Logger {
	if conn != nil && conn.Loggers.Debug != nil {
		return conn.Loggers.Debug
	}
	return noopLog
}

// SQLLog returns the configured SQL logger for conn, or a no-op logger if unset.
func (conn *DBConnection) SQLLog() Logger {
	if conn != nil && conn.Loggers.SQL != nil {
		return conn.Loggers.SQL
	}
	return noopLog
}

// PerfLog returns the configured performance logger for conn, or a no-op logger if unset.
func (conn *DBConnection) PerfLog() Logger {
	if conn != nil && conn.Loggers.Performance != nil {
		return conn.Loggers.Performance
	}
	return noopLog
}

// WithDBName clones conn's *sql.DB handle and configuration into a new DBConnection targeting database schema newName.
func WithDBName(conn *DBConnection, newName string) *DBConnection {
	cacheLangs := make([]string, len(conn.CacheLangs))
	copy(cacheLangs, conn.CacheLangs)
	return &DBConnection{
		SQLDB:      conn.SQLDB,
		DBName:     newName,
		CacheLangs: cacheLangs,
		IsSQLite:   conn.IsSQLite,
		DBType:     conn.DBType,
		Logger:     conn.Logger,
		Loggers:    conn.Loggers,
	}
}

// MconRa returns the DBConnection itself, implementing MconI and MconTxI.
func (conn *DBConnection) GetConn() *DBConnection {
	return conn
}

// TxRa returns nil since DBConnection does not carry an active SQL transaction.
func (conn *DBConnection) GetTx() *sql.Tx {
	return nil
}

// ConnectSQLitePath opens (or creates) a WAL-mode SQLite database in directory path using DBName+".db".
func (conn *DBConnection) ConnectSQLitePath(path string) error {
	if err := os.MkdirAll(path, 0755); err != nil {
		return err
	}

	dbPath := filepath.Join(path, conn.DBName+".db")
	conn.DebugLog().Println("Opening sqlite db", dbPath)
	db, err := sql.Open("sqlite", dbPath+"?_texttotime=false")
	if err != nil {
		return err
	}

	if _, err = db.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		_ = db.Close()
		return err
	}

	// Serialize writes on a single connection to prevent SQLITE_BUSY.
	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(0)

	conn.SQLDB = db
	return nil
}

// ConnectSQLite opens a SQLite database in the current working directory.
func (conn *DBConnection) ConnectSQLite() error {
	return conn.ConnectSQLitePath("./")
}

// Connect opens a local MySQL/MariaDB connection using the given credentials, selects DBName if it exists, and sets UTC time_zone.
func (conn *DBConnection) Connect(path string, user, password string) error {
	conn.DebugLog().Println("Connecting to DB")

	db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(localhost:3306)/?timeout=5s&readTimeout=3s", user, password))
	if err != nil {
		return err
	}

	db.SetConnMaxLifetime(0)

	conn.DebugLog().Println("Connected to DB")

	conn.SQLDB = db

	query := "SELECT SCHEMA_NAME FROM INFORMATION_SCHEMA.SCHEMATA WHERE SCHEMA_NAME = ?"
	dbName := ""
	err = db.QueryRow(query, conn.DBName).Scan(&dbName)
	if err == nil {
		if err := conn.ExecSQL("USE " + QuoteIdent(conn, conn.DBName)); err != nil {
			return err
		}
	}
	if err := conn.ExecSQL("SET time_zone = '+00:00'"); err != nil {
		return err
	}

	conn.DebugLog().Println("DB connection finished")
	return nil
}

// Close closes the underlying *sql.DB connection.
func (conn *DBConnection) Close() {
	if conn.SQLDB != nil {
		_ = conn.SQLDB.Close()
	}
}

// dumpMap prints each key-value pair in m to standard output for debugging.
func dumpMap(m map[string]interface{}) {
	fmt.Println("Dumping Map:")
	for key, value := range m {
		fmt.Printf("%s: %v\n", key, value)
	}
}

// capitalizeFirstLetter returns s with its first Unicode rune converted to uppercase.
func capitalizeFirstLetter(s string) string {
	// Convert string to rune slice
	runes := []rune(s)

	// Check if the first rune is a lowercase letter
	if len(runes) > 0 && unicode.IsLower(runes[0]) {
		// Capitalize the first letter
		runes[0] = unicode.ToUpper(runes[0])
	}

	// Convert back to string
	return string(runes)
}

// fillStructFromMap populates exported int and string fields on dest from a map via reflection.
func fillStructFromMap(data map[string]interface{}, dest interface{}) error {
	destValue := reflect.ValueOf(dest).Elem()

	for key, value := range data {
		field := destValue.FieldByName(capitalizeFirstLetter(key))
		if !field.IsValid() {
			continue
			//return fmt.Errorf("field %s not found in struct", key)
		}

		if !field.CanSet() {
			continue
			//return fmt.Errorf("cannot set value for field %s", key)
		}

		fieldType := field.Type()

		if fieldType.Name() == "int" {
			intVal, err := strconv.Atoi(value.(string))
			if err != nil {
				return err
			}
			field.SetInt(int64(intVal))
		}

		if fieldType.Name() == "string" {
			field.SetString(value.(string))
		}

		//fmt.Printf("type: %s \n", field)
	}

	return nil
}

// ExecSQL executes a raw SQL statement without parameters on conn.
func (conn *DBConnection) ExecSQL(query string) error {
	return conn.ExecSQLContext(context.Background(), query)
}

// ExecSQLContext executes a raw SQL statement without parameters on conn with ctx.
func (conn *DBConnection) ExecSQLContext(ctx context.Context, query string) error {
	conn.SQLLog().Println("ExecSQL ", query)
	_, err := conn.SQLDB.ExecContext(ctx, query)
	if err != nil {
		conn.ErrLog().Println(err)
	}
	return err
}

// RunQuery executes a parameterized SQL statement on conn.
func (conn *DBConnection) RunQuery(query string, vals []interface{}) error {
	return conn.ExecQueryTxContext(context.Background(), query, vals, nil)
}

// RunQueryContext executes a parameterized SQL statement on conn with ctx.
func (conn *DBConnection) RunQueryContext(ctx context.Context, query string, vals []interface{}) error {
	return conn.ExecQueryTxContext(ctx, query, vals, nil)
}

// ExecQueryTx executes a parameterized SQL statement on tx (if non-nil) or directly on conn.SQLDB.
func (conn *DBConnection) ExecQueryTx(query string, vals []interface{}, tx *sql.Tx) error {
	return conn.ExecQueryTxContext(context.Background(), query, vals, tx)
}

// ExecQueryTxContext executes a parameterized SQL statement on tx (if non-nil) or conn.SQLDB with ctx.
func (conn *DBConnection) ExecQueryTxContext(ctx context.Context, query string, vals []interface{}, tx *sql.Tx) error {
	_, err := conn.ExecQueryTxContextResult(ctx, query, vals, tx)
	return err
}

// ExecQueryTxContextResult executes a parameterized SQL statement on tx (if non-nil) or conn.SQLDB with ctx and returns the sql.Result.
func (conn *DBConnection) ExecQueryTxContextResult(ctx context.Context, query string, vals []interface{}, tx *sql.Tx) (sql.Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	conn.SQLLog().Println(query)
	conn.SQLLog().Println("arzshwnh", vals)

	res, err := conn.executor(tx).ExecContext(ctx, query, vals...)
	if err != nil {
		conn.ErrLog().Println("kweri err: ", err)
		return nil, err
	}
	return res, nil
}

// SaveItem updates the specified fields on item in table tbl.
func (conn *DBConnection) SaveItem(item DBItemI, tbl string, fields ...Field) error {
	if len(fields) == 0 {
		return nil
	}
	var updateSQL strings.Builder
	updateSQL.Grow(len(fields) * 16)
	values := make([]any, 0, len(fields)+1)

	for i, fld := range fields {
		if i > 0 {
			updateSQL.WriteString(", ")
		}
		colName := FieldName(fld)
		values = append(values, fld.ValuePtr())
		updateSQL.WriteString(QuoteIdent(conn, colName))
		updateSQL.WriteString("=?")
	}
	values = append(values, item.GetID())

	dbTbl := DBTableName(conn, tbl)
	pkCol := QuoteIdent(conn, FieldName(item.PrimaryField()))

	var queryBuilder strings.Builder
	queryBuilder.Grow(24 + len(dbTbl) + updateSQL.Len() + len(pkCol))
	queryBuilder.WriteString("UPDATE ")
	queryBuilder.WriteString(dbTbl)
	queryBuilder.WriteString(" SET ")
	queryBuilder.WriteString(updateSQL.String())
	queryBuilder.WriteString(" WHERE ")
	queryBuilder.WriteString(pkCol)
	queryBuilder.WriteString("=?")

	return conn.RunQuery(queryBuilder.String(), values)
}

// twlFieldonaRawakhlh recursively collects all non-nil struct field values from twky into malwmat.
func extractAllFields(item interface{}, info map[string]interface{}) {

	valueOfPerson := reflect.ValueOf(item)
	typ := reflect.TypeOf(item)
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			// Handle embedded structs
			extractAllFields(valueOfPerson.Field(i).Interface(), info)
		} else {
			val := valueOfPerson.Field(i).Interface()
			if val != nil {
				// Handle regular fields
				info[field.Name] = valueOfPerson.Field(i).Interface()
			}
		}
	}
}

// GetFields1 walks all Field values (including embedded structs) of pointer twky via reflection and invokes fn on each.
func GetFields1(item any, fn func(string, reflect.Type, reflect.Value)) {
	structType := reflect.TypeOf(item).Elem()
	// conn.SQLLog().Println("Ktl ", structType)
	val := reflect.ValueOf(item).Elem()

	handleEmbeddedStruct("", structType, val, fn)
}

// handleEmbeddedStruct recursively visits struct fields and embedded structs, invoking fn for each Field implementation.
func handleEmbeddedStruct(colName string, fldType reflect.Type, fieldVal reflect.Value, fn func(string, reflect.Type, reflect.Value)) {
	for i := 0; i < fldType.NumField(); i++ {
		field := fldType.Field(i)
		val := fieldVal.Field(i)

		// conn.SQLLog().Println(fld_nwm, field.Name, field.Type.Name())

		if field.Type.Kind() == reflect.Struct {
			if val.CanAddr() && val.Addr().CanInterface() {
				isFld := false
				t := val.Addr().Interface()
				switch t.(type) {
				case UnwrapFieldI:
					isFld = true
				case Field:
					//conn.SQLLog().Println("dbtwky dh")
					fn(field.Name, field.Type, val.Addr())

					isFld = true
				}

				if !isFld {
					if field.Anonymous {
						handleEmbeddedStruct(field.Name, field.Type, val, fn)
					}
				}
			}
		}
	}
}

// MconJwrkrh initializes default cache languages ("en", "ps") and no-op mutation hooks on m.
func NewDBConnection(m *DBConnection) *DBConnection {

	m.CacheLangs = []string{
		"en", "ps",
	}

	return m
}

// TableHasColumn checks whether column col exists in SQLite table tableName.
func (conn *DBConnection) TableHasColumn(tableName string, col string) (bool, error) {
	var count int
	const sqlQuery = "SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?"
	conn.SQLLog().Println(sqlQuery, tableName, col)

	err := conn.SQLDB.QueryRow(sqlQuery, tableName, col).Scan(&count)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// ModifyColumn alters a MySQL column's name and definition via ALTER TABLE CHANGE COLUMN (skipped for SQLite).
func (conn *DBConnection) ModifyColumn(tableName string, colName, newColName string, colType, defaultVal string, dryRun bool) error {
	if conn.IsSQLite {
		return nil
	}

	fieldsSql := buildAddColumnSQL1(newColName, colType, defaultVal)

	createTableSQL := fmt.Sprintf("ALTER TABLE %s CHANGE COLUMN %s %s;", DBTableName(conn, tableName), colName, fieldsSql)

	conn.SQLLog().Println(createTableSQL)

	if dryRun {
		return nil
	}

	_, err := conn.SQLDB.Exec(createTableSQL)
	if err != nil {
		conn.ErrLog().Println("Could not change column: ", err)
		return err
	}

	return nil

}

// TableKalmWachwh adds column kalm to tableName if it does not already exist.
func (conn *DBConnection) AddTableColumn(tableName string, col string, colType string, defaultVal string) error {
	fieldsSql := buildAddColumnSQL1(col, colType, defaultVal)

	if conn.IsSQLite {
		found, err := conn.TableHasColumn(tableName, col)
		if err != nil {
			conn.ErrLog().Println(err)
		}
		if found {
			return nil
		}
	}

	ifNotExists := "IF NOT EXISTS"
	if conn.IsSQLite {
		ifNotExists = ""
	}

	createTableSQL := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s;", DBTableName(conn, tableName), ifNotExists, fieldsSql)

	conn.SQLLog().Println(createTableSQL)
	_, err := conn.SQLDB.Exec(createTableSQL)
	if err != nil {
		return err
	}

	return nil
}

// TableKalmwnhSmKrh adds any missing struct fields of twky as columns on tableName.
func (conn *DBConnection) SyncTableColumns(tableName string, item DBItemI) {
	GetFields1(item, func(colName string, parent reflect.Type, fld reflect.Value) {
		//conn.SQLLog().Println("Ktl fld ", fld)
		switch f := fld.Interface().(type) {
		case Field:
			err := AddTableColumnField(conn, tableName, f)
			if err != nil {
				conn.ErrLog().Println(err)
			}
		}
	})
}

// TableJwrkrh ensures tableName exists and adds any missing columns and indexes for twky.
func (conn *DBConnection) CreateOrUpdateTable(tableName string, item DBItemI) error {

	found, err := TableExists(conn, tableName)
	if err != nil {
		return err
	}

	conn.SQLLog().Println("Table shth = ", found)

	if found {
		if _, ok := item.(interface{ IsSqliteFullTextTable() }); ok && conn.IsSQLite {
			return nil
		}

		selFields := FieldsOfType[Field](item)
		for _, v := range selFields {
			_, isPrimaryFld := v.(IsPrimaryField)
			if !isPrimaryFld {
				err = AddTableColumnField(conn, tableName, v)
				if err != nil {
					return err
				}
			}
		}

		if s, ok := item.(HasIndexes); ok {
			indexes := s.TableIndexes(conn)
			for _, v := range indexes {
				if conn.IsSQLite && v.Type == FULLTEXT {
					continue
				}
				colNames := make([]string, 0, len(v.Columns))
				for _, col := range v.Columns {
					colNames = append(colNames, FieldName(col))
				}
				if err := CreateIndex(conn, tableName, v.Name, v.Type, colNames); err != nil {
					return err
				}
			}
		}
		return nil
	}

	return conn.CreateTableOnly(tableName, item)

}

// TableJwrkrhSrf creates a new table (or SQLite FTS5 virtual table) for twky with all columns and indexes.
func (conn *DBConnection) CreateTableOnly(tableName string, item DBItemI) error {

	selFields := FieldsOfType[Field](item)

	if _, ok := item.(interface{ IsSqliteFullTextTable() }); ok && conn.IsSQLite {

		fieldNames := getFieldNames(selFields)
		sql := fmt.Sprintf("CREATE VIRTUAL TABLE %s USING fts5(%s)", DBTableName(conn, tableName), strings.Join(fieldNames, ","))
		_, err := conn.SQLDB.Exec(sql)
		if err != nil {
			return err
		}

		return nil
	}

	var fieldsSQL strings.Builder
	hasFields := false
	appendFieldSQL := func(part string) {
		if hasFields {
			fieldsSQL.WriteString(", ")
		}
		hasFields = true
		fieldsSQL.WriteString(part)
	}

	for _, fld := range selFields {
		s, ok := fld.(CacheField)
		if ok {
			conn.SQLLog().Println(tableName + " cache fld: " + s.CacheColumnName("en"))
			conn.SQLLog().Println("cache zbe: ", conn.CacheLangs)
			for _, v := range conn.CacheLangs {
				appendFieldSQL(buildAddColumnSQL1(s.CacheColumnName(v), GetInsertFieldSQLType(fld, conn), GetColumnDefaultValue(conn, fld)))
			}
		} else {
			appendFieldSQL(buildAddColumnSQL1(FieldName(fld), GetInsertFieldSQLType(fld, conn), GetColumnDefaultValue(conn, fld)))
		}

	}

	if !conn.IsSQLite {

		if s, ok := item.(HasIndexes); ok {
			indexes := s.TableIndexes(conn)

			for _, v := range indexes {
				if v.Type == FULLTEXT {
					continue
				}
				colNames := getFieldNames(v.Columns)
				appendFieldSQL(buildIndexSQL(v.Name, v.Type, colNames))
			}
		}
	}

	// Create the SQL statement to create the table
	createTableSQL := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (%s)", DBTableName(conn, tableName), fieldsSQL.String())

	conn.SQLLog().Println(createTableSQL)

	// Execute the SQL statement
	_, err := conn.SQLDB.Exec(createTableSQL)
	if err != nil {
		return err
	}

	if conn.IsSQLite {
		if s, ok := item.(HasIndexes); ok {
			for _, v := range s.TableIndexes(conn) {
				if v.Type == FULLTEXT {
					continue
				}
				colNames := getFieldNames(v.Columns)
				if err := CreateIndex(conn, tableName, v.Name, v.Type, colNames); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// Supported SQL index definitions.
const (
	IND      IndexType = "INDEX"
	FULLTEXT IndexType = "FULLTEXT KEY"
	UNIQ     IndexType = "UNIQUE INDEX"
)
