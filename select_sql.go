package za

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// JoinBasic joins takl2 onto takl1 on takl1_fld = takl2_fld, optionally switching to a LEFT JOIN with fallback OR conditions (ya_nwr_chrthh).
func JoinBasic(sel1 SelectI, sel1Fld Field, sel2 SelectI, sel2Fld Field, f func(DBItemI) []Field, extraWheres []WhereI) {
	sd := sel2.GetSelectBasic()
	sd1 := sel1.GetSelectBasic()
	joins := Join1[DBItemI]{}
	joins.Table = sd.Table
	joins.WhereMany = WhereMany{}

	joins.WhereMany.SubWhere = append(joins.WhereMany.SubWhere, WhereTable{Table: sd.Table, Where: Where{sel2Fld, "=", TableField{sd1.Table, sel1Fld}}})
	joins.WhereMany.SubWhere = append(joins.WhereMany.SubWhere, sd.wheres...)

	joins.Groups = sd.groupBy

	joins.SelectFields = f
	sd1.joins = append(sd1.joins, &joins)

	if extraWheres != nil {
		cd := WhereMany{}
		cd.Type = ANY
		cd.SubWhere = append(cd.SubWhere, &joins.WhereMany)
		cd.SubWhere = append(cd.SubWhere, extraWheres...)
		sd1.wheres = append(sd1.wheres, &cd)
		joins.Type = LEFT

	}

	sd1.joins = append(sd1.joins, sd.joins...)
}

// Wtrh joins Query takl2 onto takl1 on takl1_fld = takl2_fld, optionally using a LEFT JOIN with fallback OR conditions.
func JoinQuery[PT1 CanSelect[PT1], PT2 CanSelect[PT2]](sel1 Query[PT1], sel1Fld Field, sel2 Query[PT2], sel2Fld Field, f func(PT1) []Field, extraWheres []WhereI) {
	joins := Join1[PT1]{}
	joins.Table = sel2.S.Table
	joins.WhereMany = WhereMany{}

	joins.WhereMany.SubWhere = append(joins.WhereMany.SubWhere, WhereTable{Table: sel2.S.Table, Where: Where{sel2Fld, "=", TableField{sel1.S.Table, sel1Fld}}})
	joins.WhereMany.SubWhere = append(joins.WhereMany.SubWhere, sel2.S.wheres...)

	joins.Groups = sel2.S.groupBy

	joins.SelectFields = f
	sel1.S.joins = append(sel1.S.joins, &joins)

	if extraWheres != nil {
		cd := WhereMany{}
		cd.Type = ANY
		cd.SubWhere = append(cd.SubWhere, &joins.WhereMany)
		cd.SubWhere = append(cd.SubWhere, extraWheres...)
		sel1.S.wheres = append(sel1.S.wheres, &cd)
		joins.Type = LEFT

	}

	sel1.S.joins = append(sel1.S.joins, sel2.S.joins...)
}

// Wtrh2 joins a child Query (takl2) onto its parent Query (takl1) using primary/foreign keys.
func JoinChildQuery[PT1 CanSelect[PT1], PT2 interface {
	CanSelect[PT2]
	ChildItemI
}](sel1 Query[PT1], sel2 Query[PT2], f func(PT1) []Field, extraWheres []WhereI) {
	item1 := sel1.Tmplt
	item2 := sel2.Tmplt

	JoinQuery(sel1, item1.PrimaryField(), sel2, item2.ParentJoinField(), f, extraWheres)
}

// WtrhPlarTakl joins a parent Query (takl2) onto a child Query (takl1) via the child's parent foreign key.
func JoinParentQuery[PT1 interface {
	CanSelect[PT1]
	ChildItemI
}, PT2 CanSelect[PT2]](sel1 Query[PT1], sel2 Query[PT2], f func(PT1) []Field, extraWheres []WhereI) {
	item1 := sel1.Tmplt
	item2 := sel2.Tmplt

	JoinQuery(sel1, item1.ParentJoinField(), sel2, item2.PrimaryField(), f, extraWheres)
}

// Wtrh3 joins takl2 onto takl1 using the paired join fields returned by PlarTableTrlyFldDer.
func JoinChildMultiQuery[PT1 CanSelect[PT1], PT2 interface {
	CanSelect[PT2]
	ChildTableMulti[PT1]
}](sel1 Query[PT1], sel2 Query[PT2], f func(PT1) []Field) {
	item1 := sel1.Tmplt
	item2 := sel2.Tmplt

	fields2, fields1 := item2.ParentTableJoinFields(item1)

	JoinQuery(sel1, fields1[0], sel2, fields2[0], f, nil)
}

// Wtrh4 appends a join of type trl_dwl from takl2 onto Select query takl1 on takl1_fld = takl2_fld.
func JoinSelectQuery[T1 any, PT1 interface {
	*T1
	DBItemI
}](sel1 *Select[T1, PT1], sel2 SelectI, sel1Fld Field, sel2Fld Field, f func(PT1) []Field, joinType JoinType) {
	joins := Join1[PT1]{}
	joins.Table = sel2.GetSelectBasic().Table
	joins.WhereMany = WhereMany{}

	joins.WhereMany.SubWhere = append(joins.WhereMany.SubWhere, Where{sel2Fld, "=", TableField{sel1.Table, sel1Fld}})
	for _, v := range sel2.GetWheres() {
		joins.WhereMany.SubWhere = append(joins.WhereMany.SubWhere, v)
	}

	joins.Type = joinType
	joins.SelectFields = f
	sel1.joins = append(sel1.joins, &joins)
}

// PanwShmerRa executes a COUNT(*) query for takl and returns the total number of pages based on takl.Limit.
func GetPageCount(sel SelectI) int {

	count, err := Count(sel)
	if err != nil {
		sel.GetSelectBasic().DBConnection.ErrLog().Println("shmer wnshw err:", err)
	}
	sel.GetSelectBasic().DBConnection.SQLLog().Println("twkw shmer = ", count)

	return CalcPageCount(sel, count)
}

// PanwShmerRa1 calculates the ceiling page count given total item count twkw_shmar and takl's Limit.
func CalcPageCount(sel SelectI, pageSize int) int {
	limitClause := sel.GetSelectBasic().Limit

	sel.GetSelectBasic().DBConnection.SQLLog().Println("brid = ", limitClause)

	if limitClause > 0 {
		ceil := (pageSize + limitClause - 1) / limitClause
		return ceil
	}

	return 0
}

// Count runs a COUNT(*) query (wrapping grouped queries in a subquery) and returns the total matching row count.
func Count(sel SelectI) (int, error) {
	base := sel.GetSelectBasic()
	sqlQuery := ""
	var vals []any
	if len(base.groupBy) > 0 {
		builtQuery := buildSQL(sel, []string{"1"}, false)
		sqlQuery = fmt.Sprintf("SELECT COUNT(*) FROM (%s) AS DTA", builtQuery.sqlQuery)
		vals = builtQuery.vals
	} else {
		builtQuery := buildSQL(sel, []string{"COUNT(*)"}, false)
		sqlQuery = builtQuery.sqlQuery
		vals = builtQuery.vals
	}

	base.DBConnection.SQLLog().Println("twkw_shmer_ra", sqlQuery, vals)
	rows, err := base.DBConnection.executor(base.Tx).QueryContext(base.queryContext(), sqlQuery, vals...)
	if err != nil {
		return 0, errors.New("Query error: " + err.Error() + " SQL: " + sqlQuery + " Args: " + strconv.Itoa(len(vals)))
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		if err := rows.Scan(&count); err != nil {
			return 0, errors.New("Scan error: " + err.Error() + " SQL: " + sqlQuery)
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	return count, nil
}

// DistinctFieldSelect wraps a Field for selecting distinct values.
type DistinctFieldSelect struct {
	fld Field
}

// SelectDistinctValues queries and returns all DISTINCT values of fld matching sel's conditions.
func SelectDistinctValues[ZangryFld any, PFld interface {
	*ZangryFld
	Field
}](sel SelectI, fld PFld) ([]PFld, error) {
	base := sel.GetSelectBasic()
	builtQuery := buildSQL(sel, []string{"DISTINCT " + QuoteIdent(base.DBConnection, FieldName(fld))}, false)

	base.DBConnection.incQueryCount()

	base.DBConnection.SQLLog().Println(builtQuery.sqlQuery, "args: ", builtQuery.vals)

	rows, err := base.DBConnection.executor(base.Tx).QueryContext(base.queryContext(), builtQuery.sqlQuery, builtQuery.vals...)
	if err != nil {
		return nil, errors.New("Prepare error: " + err.Error() + " SQL: " + builtQuery.sqlQuery)
	}
	defer rows.Close()

	info := []PFld{}
	for rows.Next() {
		b := PFld(new(ZangryFld))
		if err := rows.Scan(b.ValuePtr()); err != nil {
			return nil, errors.New("Scan error: " + err.Error() + " SQL: " + builtQuery.sqlQuery)
		}
		info = append(info, b)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return info, nil
}

// sql_jwrkrh assembles the complete SELECT SQL query string and bound argument slice for takl.
func buildSQL(sel SelectI, colNames []string, useLimit bool) builtQuery {
	return buildSQLWithWriter(sel, len(colNames), func(qb *strings.Builder) {
		for i, c := range colNames {
			if i > 0 {
				qb.WriteString(", ")
			}
			qb.WriteString(c)
		}
	}, useLimit)
}

func buildSQLWithWriter(sel SelectI, colCountHint int, writeCols func(*strings.Builder), useLimit bool) builtQuery {
	var vals []any

	selectBasicFields := sel.GetSelectBasic()

	var joinVals []any
	var joinSQL strings.Builder
	for _, v := range selectBasicFields.joins {
		whereMany := v.GetWhereMany()

		joinType := "INNER"
		switch v.GetType() {
		case LEFT:
			joinType = "LEFT"
		case LEFT_OUTER:
			joinType = "LEFT OUTER"
		}

		sql, val := whereMany.CreateSql(v.GetTable())

		joinSQL.WriteByte(' ')
		joinSQL.WriteString(joinType)
		joinSQL.WriteString(" JOIN ")
		joinSQL.WriteString(DBTableName(sel.GetSelectBasic().DBConnection, v.GetTable()))
		joinSQL.WriteString(" ON ")
		joinSQL.WriteString(sql)

		joinVals = append(joinVals, val...)
	}

	if selectBasicFields.Debug {
		if len(joinVals) != 0 {
			sel.GetSelectBasic().DBConnection.SQLLog().Println("trl arzshtwnh: ", joinVals)
		}
	}

	if len(joinVals) > 0 {
		vals = append(joinVals, vals...)
	}

	whereSQL, whereVals := buildWhereSQL(sel)
	if len(whereVals) > 0 {
		vals = append(vals, whereVals...)
	}

	page := selectBasicFields.Page
	limitClause := selectBasicFields.Limit

	if page == 0 {
		page = 1
	}

	offset := 0
	if limitClause > 0 {
		offset = (page - 1) * limitClause
	}

	var groupSQL strings.Builder
	groups := selectBasicFields.groupBy
	hasGroup := false
	for _, v := range groups {
		if hasGroup {
			groupSQL.WriteByte(',')
		} else {
			groupSQL.WriteString("GROUP BY ")
			hasGroup = true
		}
		for i, f := range v.Fields {
			if i > 0 {
				groupSQL.WriteByte(',')
			}
			groupSQL.WriteString(QualifiedField(sel, f))
		}
	}

	for _, v := range selectBasicFields.joins {
		for _, joinGroup := range v.GetGroups() {
			if hasGroup {
				groupSQL.WriteByte(',')
			} else {
				groupSQL.WriteString("GROUP BY ")
				hasGroup = true
			}
			for i, f := range joinGroup.Fields {
				if i > 0 {
					groupSQL.WriteByte(',')
				}
				groupSQL.WriteString(QualifiedTableField(sel, v.GetTable(), f))
			}
		}
	}
	if hasGroup && len(selectBasicFields.having) > 0 {
		groupSQL.WriteString(" HAVING ")
		for i, v := range selectBasicFields.having {
			if i > 0 {
				groupSQL.WriteString(" AND ")
			}
			s, m := v.CreateSql(selectBasicFields.Table)
			groupSQL.WriteString(s)
			vals = append(vals, m...)
		}
	}

	var orderSQL strings.Builder
	orderClauses := selectBasicFields.orderBy
	if len(orderClauses) > 0 {
		orderSQL.WriteString("ORDER BY ")
		for i, v := range orderClauses {
			if i > 0 {
				orderSQL.WriteByte(',')
			}
			orderSQL.WriteString(QualifiedField(sel, v.Field))
			orderSQL.WriteByte(' ')
			orderSQL.WriteString(string(v.OrderByType))
		}
	}

	var queryBuilder strings.Builder
	queryBuilder.Grow(64 + colCountHint*16 + joinSQL.Len() + len(whereSQL) + groupSQL.Len() + orderSQL.Len())
	queryBuilder.WriteString("SELECT ")
	writeCols(&queryBuilder)
	queryBuilder.WriteString(" FROM ")
	queryBuilder.WriteString(DBTableName(selectBasicFields.DBConnection, selectBasicFields.Table))
	queryBuilder.WriteByte(' ')
	if joinSQL.Len() > 0 {
		queryBuilder.WriteString(joinSQL.String())
		queryBuilder.WriteByte(' ')
	}
	if whereSQL != "" {
		queryBuilder.WriteString(whereSQL)
		queryBuilder.WriteByte(' ')
	}
	if groupSQL.Len() > 0 {
		queryBuilder.WriteString(groupSQL.String())
		queryBuilder.WriteByte(' ')
	}
	if orderSQL.Len() > 0 {
		queryBuilder.WriteString(orderSQL.String())
		queryBuilder.WriteByte(' ')
	}
	if useLimit && limitClause > 0 {
		queryBuilder.WriteString("LIMIT ")
		queryBuilder.WriteString(strconv.Itoa(offset))
		queryBuilder.WriteByte(',')
		queryBuilder.WriteString(strconv.Itoa(limitClause))
		queryBuilder.WriteByte(' ')
	}
	if !selectBasicFields.DBConnection.IsSQLite && selectBasicFields.Tx != nil && selectBasicFields.ForUpdate {
		queryBuilder.WriteString("FOR UPDATE")
	}
	query := queryBuilder.String()

	if selectBasicFields.Debug {
		selectBasicFields.DBConnection.SQLLog().Println(selectBasicFields.DBConnection.DBName, "tx=", selectBasicFields.Tx != nil, query, "arzshtwnh: ", vals)
	}

	return builtQuery{sqlQuery: query, vals: vals}
}

// chrthh_sql_jwrkrh builds the WHERE clause string and bound parameter slice for takl.
func buildWhereSQL(sel SelectI) (string, []any) {
	wheres := sel.GetSelectBasic().wheres
	n := len(wheres)
	if n == 0 {
		return "", nil
	}
	if n == 1 {
		sql, vals := wheres[0].CreateSql(sel.GetSelectBasic().Table)
		return "WHERE " + sql, vals
	}
	allWheres := WhereMany{
		Type:     ALL,
		SubWhere: wheres,
	}
	sql, vals := allWheres.CreateSql(sel.GetSelectBasic().Table)
	return "WHERE " + sql, vals
}

// DBTableName returns the dialect-appropriate quoted table reference (table for SQLite, schema.table for MySQL).
func DBTableName(conn *DBConnection, tableName string) string {
	if conn != nil && conn.IsSQLite {
		return QuoteIdent(conn, tableName)
	}
	if conn == nil || conn.DBName == "" {
		return QuoteIdent(conn, tableName)
	}
	return QuoteIdent(conn, conn.DBName) + "." + QuoteIdent(conn, tableName)
}

// Dmp_twki logs each item in slice t using Dmp_twky.
func DumpItems[A any](t []A) {
	for _, v := range t {
		DumpItem(v)
	}
}

// Dmp_twky logs the Go type and JSON representation of t to the debug logger.
func DumpItem(t any) {
}

// kweri_jwrwl holds a compiled SQL query string and its positional bind arguments.
type builtQuery struct {
	sqlQuery string
	vals     []any
}

// takl_kweri executes the built SELECT query on mcon (or active Tx) and scans each row using twky_brkhe_chargy.
func execSelectQuery(sel SelectI, item DBItemI, selFields []Field, allocRow func() (DBItemI, []Field)) error {
	baseFields := sel.GetSelectBasic()
	conn := baseFields.DBConnection
	table := baseFields.Table

	colCountHint := len(selFields)
	for _, v := range baseFields.joins {
		colCountHint += len(v.GetSelectFields(item))
	}

	builtQuery := buildSQLWithWriter(sel, colCountHint, func(qb *strings.Builder) {
		first := true
		for _, v := range selFields {
			colName := FieldName(v)
			if s1, ok := v.(CacheField); ok {
				colName = s1.CacheColumnName(baseFields.Lang)
			}

			if _, ok := v.(PointFieldI); ok {
				if !first {
					qb.WriteString(", ")
				}
				first = false
				if conn != nil && conn.IsSQLite {
					qb.WriteString("CASE WHEN json_valid(")
					qb.WriteString(table)
					qb.WriteByte('.')
					qb.WriteString(colName)
					qb.WriteString(") THEN COALESCE(CAST(json_extract(")
					qb.WriteString(table)
					qb.WriteByte('.')
					qb.WriteString(colName)
					qb.WriteString(", '$.x') AS REAL), 0) ELSE 0 END, ")
					qb.WriteString("CASE WHEN json_valid(")
					qb.WriteString(table)
					qb.WriteByte('.')
					qb.WriteString(colName)
					qb.WriteString(") THEN COALESCE(CAST(json_extract(")
					qb.WriteString(table)
					qb.WriteByte('.')
					qb.WriteString(colName)
					qb.WriteString(", '$.y') AS REAL), 0) ELSE 0 END")
				} else {
					qb.WriteString("COALESCE(ST_X(")
					qb.WriteString(table)
					qb.WriteByte('.')
					qb.WriteString(colName)
					qb.WriteString("), 0), COALESCE(ST_Y(")
					qb.WriteString(table)
					qb.WriteByte('.')
					qb.WriteString(colName)
					qb.WriteString("), 0)")
				}
			} else if _, isAgg := v.(interface{ GetType() AggregateType }); isAgg {
				if !first {
					qb.WriteString(", ")
				}
				first = false
				qb.WriteString(QualifiedTableField(sel, table, v))
			} else if _, isAgg := v.(interface{ Fld_chargy() AggregateType }); isAgg {
				if !first {
					qb.WriteString(", ")
				}
				first = false
				qb.WriteString(QualifiedTableField(sel, table, v))
			} else {
				if !first {
					qb.WriteString(", ")
				}
				first = false
				qb.WriteString(table)
				qb.WriteByte('.')
				qb.WriteString(colName)
			}
		}

		for _, v := range baseFields.joins {
			joinTbl := v.GetTable()
			joinParts := v.GetSelectFields(item)
			isLeft := v.GetType() == LEFT
			for _, part := range joinParts {
				if !first {
					qb.WriteString(", ")
				}
				first = false
				if isLeft {
					defaultVal := defaultColumnValue(GetFieldSQLType(part, conn))
					qb.WriteString("COALESCE(")
					qb.WriteString(joinTbl)
					qb.WriteByte('.')
					qb.WriteString(FieldName(part))
					qb.WriteString(", ")
					qb.WriteString(defaultVal)
					qb.WriteByte(')')
				} else {
					qb.WriteString(joinTbl)
					qb.WriteByte('.')
					qb.WriteString(FieldName(part))
				}
			}
		}
	}, true)

	conn.incQueryCount()
	sqlLog := conn.SQLLog()
	if sqlLog != noopLog {
		sqlLog.Println(builtQuery.sqlQuery, "args: ", builtQuery.vals)
	}

	rows, err := conn.executor(baseFields.Tx).QueryContext(baseFields.queryContext(), builtQuery.sqlQuery, builtQuery.vals...)
	if err != nil {
		err = errors.New("Query error: " + err.Error() + " SQL: " + builtQuery.sqlQuery + " Args: " + strconv.Itoa(len(builtQuery.vals)))
		sel.GetSelectBasic().DBConnection.ErrLog().Println(err)
		return err
	}
	defer rows.Close()

	j := 0
	columnValues := make([]any, 0, len(selFields))
	var rowFields []Field
	hasJoins := len(baseFields.joins) > 0
	// Iterate through the result set
	for rows.Next() {

		newItem, itemFields := allocRow()

		scanFields := itemFields
		if hasJoins {
			rowFields = append(rowFields[:0], itemFields...)
			for _, v := range baseFields.joins {
				rowFields = append(rowFields, v.GetSelectFields(newItem)...)
			}
			scanFields = rowFields
		}

		columnValues = columnValues[:0]
		if cap(columnValues) < len(scanFields) {
			columnValues = make([]any, 0, len(scanFields))
		}

		for _, v := range scanFields {
			switch s := v.(type) {
			case HasMultiValues:
				columnValues = append(columnValues, s.AllValuePtrs()...)
			default:
				columnValues = append(columnValues, v.ValuePtr())
			}
		}

		// Scan the values into the columnValues slice
		if err := rows.Scan(columnValues...); err != nil {
			return errors.New("Scan error: " + err.Error() + " SQL: " + builtQuery.sqlQuery)
		}

		//sql_logger.Println(nwy_twky)

		//sql_logger.Println(rowData)

		// sel.GetSelectBasic().DBConnection.SQLLog().Println("scanned item ", nwy_twky)
		//sql_logger.Printf("new obj fld addr=%p", any(s).(Adm_azmeshti_Table))

		GetDBItemBase := newItem.GetDBItemBase()
		GetDBItemBase.Query = sel
		GetDBItemBase.Conn = baseFields.DBConnection
		GetDBItemBase.Table = baseFields.Table
		GetDBItemBase.ID.Value = newItem.PrimaryKeyField().GetPrimaryValue()

		j++
	}
	if sqlLog != noopLog {
		sqlLog.Println("selected items: ", j)
	}

	// Check for errors from iterating over rows
	if err := rows.Err(); err != nil {
		return err
	}
	return nil
}

// Operator represents a SQL comparison operator used in WHERE conditions.
type Operator string

// d is an internal marker method on Operator.
func (a *Operator) d() {

}

// Common SQL comparison operators.
const (
	Eq        Operator = "="
	NEq       Operator = "!="
	IN        Operator = "IN"
	NotIn     Operator = "NOT IN"
	Gt        Operator = ">"
	Gte       Operator = ">="
	Lt        Operator = "<"
	Lte       Operator = "<="
	Like      Operator = "LIKE"
	NotLike   Operator = "NOT LIKE"
	IsNull    Operator = "IS NULL"
	IsNotNull Operator = "IS NOT NULL"

	OpEq  Operator = Eq
	OpNEq Operator = NEq
	OpGt  Operator = Gt
	OpGte Operator = Gte
	OpLt  Operator = Lt
	OpLte Operator = Lte
)

// WhereType specifies how sub-conditions in WhereMany are combined (AND vs OR).
type WhereType uint

// Logical combinators for WhereMany condition groups.
const (
	ALL WhereType = iota
	ANY
)

// WhereMany groups multiple WhereI conditions combined with AND (ALL) or OR (ANY).
type WhereMany struct {
	Type     WhereType
	SubWhere []WhereI
}

// WhereI is implemented by SQL WHERE/HAVING predicate builders.
type WhereI interface {
	CreateSql(table string) (string, []any)
}

// ChrthhMatch represents a MySQL FULLTEXT MATCH(...) AGAINST(? IN BOOLEAN MODE) predicate.
type WhereMatch struct {
	Fields []Field
	Value  string
}

// CreateSql renders the MySQL MATCH ... AGAINST predicate and returns its argument slice.
func (cond WhereMatch) CreateSql(tbl string) (string, []any) {

	var sb strings.Builder
	sb.WriteString("MATCH(")
	for i, f := range cond.Fields {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(FieldName(f))
	}
	sb.WriteString(") AGAINST(? IN BOOLEAN MODE)")

	return sb.String(), []any{cond.Value}
}

// ChrthhMatchSqlite represents a SQLite FTS5 MATCH ? predicate.
type WhereMatchSQLite struct {
	Fields []Field
	Value  string
}

// CreateSql renders the SQLite FTS5 MATCH predicate and returns its argument slice.
func (cond WhereMatchSQLite) CreateSql(tbl string) (string, []any) {

	sql := fmt.Sprintf("%s MATCH ?", tbl)

	return sql, []any{cond.Value}
}

// ChrthhSQL represents a raw SQL predicate string with bound parameter arguments.
type WhereSQL struct {
	Sql  string
	Args []any
}

// CreateSql returns the raw SQL fragment and parameter arguments verbatim.
func (cond WhereSQL) CreateSql(tbl string) (string, []any) {
	return cond.Sql, cond.Args
}

// Chrthh represents a binary comparison predicate (<table.Left> <Alamh> <Arzsht>).
type Where struct {
	Left  Field
	Op    Operator
	Value any
}

// Chrthh2 wraps Chrthh with an explicit table qualifier (Table) overriding the default table name.
type WhereTable struct {
	Table string
	Where
}

// CreateSql renders Chrthh2 using chrthh.Table if non-empty, otherwise falling back to Table.
func (cond WhereTable) CreateSql(tbl string) (string, []any) {
	if cond.Table != "" {
		return cond.Where.CreateSql(cond.Table)
	}
	return cond.Where.CreateSql(tbl)
}

// WhereIn represents a SQL IN (or NOT IN) predicate over a slice of values.
type WhereIn[T any] struct {
	Field    Field
	Operator Operator
	Value    []T
}

// TaklFld qualifies a Field with an explicit table name (Table) for cross-table comparisons in JOIN/WHERE clauses.
type TableField struct {
	Table string
	Field
}

// CreateSql renders the parenthesized AND or OR group of sub-conditions and aggregates their arguments.
func (where *WhereMany) CreateSql(tbl string) (string, []any) {
	vals := []any{}
	if where.Type != ALL && where.Type != ANY {
		for _, v := range where.SubWhere {
			_, subVals := v.CreateSql(tbl)
			vals = append(vals, subVals...)
		}
		return "", vals
	}

	sep := " AND "
	if where.Type == ANY {
		sep = " OR "
	}

	var sb strings.Builder
	sb.Grow(len(where.SubWhere) * 24)
	sb.WriteByte('(')
	for i, v := range where.SubWhere {
		if i > 0 {
			sb.WriteString(sep)
		}
		subSQL, subVals := v.CreateSql(tbl)
		sb.WriteString(subSQL)
		vals = append(vals, subVals...)
	}
	sb.WriteByte(')')

	return sb.String(), vals
}

// CreateSql renders the parameterized IN (...) clause and returns its bound value slice.
// When Value is empty, emits a valid boolean literal (1 = 0 for IN, 1 = 1 for NOT IN) instead of invalid SQL.
func (cond *WhereIn[d]) CreateSql(tbl string) (string, []any) {
	if len(cond.Value) == 0 {
		if strings.EqualFold(strings.TrimSpace(string(cond.Operator)), string(NotIn)) {
			return "1 = 1", nil
		}
		return "1 = 0", nil
	}

	vals := make([]any, 0, len(cond.Value))

	var valSQL strings.Builder
	valSQL.Grow(2 + len(cond.Value)*3)
	valSQL.WriteByte('(')
	for i, v := range cond.Value {
		if i > 0 {
			valSQL.WriteString(", ")
		}
		valSQL.WriteByte('?')
		vals = append(vals, v)
	}
	valSQL.WriteByte(')')

	sql := fmt.Sprintf("%s.%s %s %s", tbl, FieldName(cond.Field), cond.Operator, valSQL.String())

	return sql, vals
}

// CreateSql renders the binary comparison predicate, supporting bound values, TableField column references, and unary IS NULL / IS NOT NULL operators.
func (cond Where) CreateSql(tbl string) (string, []any) {
	if cond.Op == IsNull || cond.Op == IsNotNull {
		return tbl + "." + FieldName(cond.Left) + " " + string(cond.Op), nil
	}

	var vals []any
	valSQL := "?"
	if s, ok := cond.Value.(TableField); ok {
		valSQL = s.Table + "." + FieldName(s.Field)
	} else {
		vals = []any{cond.Value}
	}

	return tbl + "." + FieldName(cond.Left) + " " + string(cond.Op) + " " + valSQL, vals
}
