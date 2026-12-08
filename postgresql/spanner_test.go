// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package spannerpg

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"cloud.google.com/go/spanner/admin/database/apiv1/databasepb"
	"cloud.google.com/go/spanner/apiv1/spannerpb"
	spannerparser "github.com/googleapis/go-sql-spanner/parser"
	"github.com/googleapis/go-sql-spanner/testutil"
	"google.golang.org/protobuf/types/known/structpb"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var errQueryRecorded = errors.New("query recorded")

type recordingConnPool struct {
	mu      sync.Mutex
	queries []string
}

func (p *recordingConnPool) PrepareContext(_ context.Context, _ string) (*sql.Stmt, error) {
	return nil, errQueryRecorded
}

func (p *recordingConnPool) ExecContext(_ context.Context, query string, _ ...interface{}) (sql.Result, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.queries = append(p.queries, query)
	return nil, errQueryRecorded
}

func (p *recordingConnPool) QueryContext(_ context.Context, query string, _ ...interface{}) (*sql.Rows, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.queries = append(p.queries, query)
	return nil, errQueryRecorded
}

func (p *recordingConnPool) QueryRowContext(_ context.Context, query string, _ ...interface{}) *sql.Row {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.queries = append(p.queries, query)
	return nil
}

func (p *recordingConnPool) lastQuery() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.queries) == 0 {
		return ""
	}
	return p.queries[len(p.queries)-1]
}

func setupRecordingAutoOrderByDB(t *testing.T, namer schema.Namer) (*gorm.DB, *recordingConnPool) {
	t.Helper()

	pool := &recordingConnPool{}
	dialector := NewWithSpannerConfig(postgres.Config{
		Conn: pool,
	}, SpannerConfig{
		AutoOrderByPk: true,
	})
	cfg := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	}
	if namer != nil {
		cfg.NamingStrategy = namer
	}
	db, err := gorm.Open(dialector, cfg)
	if err != nil {
		t.Fatalf("failed to open gorm db: %v", err)
	}
	return db, pool
}

func executeRecordedQuery(t *testing.T, db *gorm.DB, pool *recordingConnPool, dest interface{}) string {
	t.Helper()

	err := db.Find(dest).Error
	if !errors.Is(err, errQueryRecorded) {
		t.Fatalf("unexpected query error\nGot:  %v\nWant: %v", err, errQueryRecorded)
	}
	gotSQL := pool.lastQuery()
	if gotSQL == "" {
		t.Fatal("expected query to be recorded, got empty string")
	}
	return gotSQL
}

type injectionTableAutoIncModel struct {
	ID   uint `gorm:"primarykey;autoIncrement"`
	Name string
}

func (injectionTableAutoIncModel) TableName() string {
	return `singers"); DROP TABLE users; --`
}

type customPKAutoIncModel struct {
	ID   uint `gorm:"primarykey;autoIncrement;column:my\"pk"`
	Name string
}

func (customPKAutoIncModel) TableName() string {
	return `my"table`
}

type sentinelNamesAutoIncModel struct {
	ID   uint `gorm:"primarykey;autoIncrement;column:~~~py~~~"`
	Name string
}

func (sentinelNamesAutoIncModel) TableName() string {
	return "~~~ct~~~"
}

type schemaQualifiedTableAutoIncModel struct {
	ID   uint `gorm:"primarykey;autoIncrement"`
	Name string
}

func (schemaQualifiedTableAutoIncModel) TableName() string {
	return "public.singers"
}

type injectionColumnNamer struct {
	schema.NamingStrategy
	columnName string
}

func (n injectionColumnNamer) ColumnName(table, column string) string {
	if column == "ID" {
		return n.columnName
	}
	return n.NamingStrategy.ColumnName(table, column)
}

func TestAutoOrderBy_AutoIncrement(t *testing.T) {
	t.Parallel()

	pgParser, err := spannerparser.NewStatementParser(databasepb.DatabaseDialect_POSTGRESQL, 0)
	if err != nil {
		t.Fatalf("failed to create statement parser: %v", err)
	}

	tests := []struct {
		name      string
		tableName string
		dest      func() interface{}
		wantSQL   string
	}{
		{
			name: "standard table and pk",
			dest: func() interface{} {
				type standardSinger struct {
					ID   uint `gorm:"primarykey;autoIncrement"`
					Name string
				}
				return &[]standardSinger{}
			},
			wantSQL: `SELECT * FROM "standard_singers" ORDER BY spanner.bit_reverse("standard_singers"."id", true)`,
		},
		{
			name:      "hyphenated table via db.Table",
			tableName: "my-singers",
			dest: func() interface{} {
				type row struct {
					ID   uint `gorm:"primarykey;autoIncrement"`
					Name string
				}
				return &[]row{}
			},
			wantSQL: `SELECT * FROM "my-singers" ORDER BY spanner.bit_reverse("my-singers"."id", true)`,
		},
		{
			name: "schema-qualified TableName",
			dest: func() interface{} {
				return &[]schemaQualifiedTableAutoIncModel{}
			},
			wantSQL: `SELECT * FROM "public"."singers" ORDER BY spanner.bit_reverse("singers"."id", true)`,
		},
		{
			name: "injection payload in TableName",
			dest: func() interface{} {
				return &[]injectionTableAutoIncModel{}
			},
			wantSQL: `SELECT * FROM "singers""); DROP TABLE users; --" ORDER BY spanner.bit_reverse("singers""); DROP TABLE users; --"."id", true)`,
		},
		{
			name: "double quotes in both table and column",
			dest: func() interface{} {
				return &[]customPKAutoIncModel{}
			},
			wantSQL: `SELECT * FROM "my""table" ORDER BY spanner.bit_reverse("my""table"."my""pk", true)`,
		},
		{
			name: "GORM sentinel names in table and pk",
			dest: func() interface{} {
				return &[]sentinelNamesAutoIncModel{}
			},
			wantSQL: `SELECT * FROM "~~~ct~~~" ORDER BY spanner.bit_reverse("~~~ct~~~"."~~~py~~~", true)`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			db, pool := setupRecordingAutoOrderByDB(t, nil)
			queryDB := db
			if tc.tableName != "" {
				queryDB = db.Table(tc.tableName)
			}
			gotSQL := executeRecordedQuery(t, queryDB, pool, tc.dest())
			if g, w := gotSQL, tc.wantSQL; g != w {
				t.Errorf("SQL mismatch\nGot:  %s\nWant: %s", g, w)
			}

			hasMultiple, _, err := pgParser.Split(gotSQL)
			if err != nil {
				t.Fatalf("StatementParser.Split failed: %v", err)
			}
			if g, w := hasMultiple, false; g != w {
				t.Errorf("StatementParser.Split detected multiple statements\nGot:  %v\nWant: %v", g, w)
			}
		})
	}
}

func TestAutoOrderBy_SemicolonInjectionInPrimaryKeyName(t *testing.T) {
	t.Parallel()

	pgParser, err := spannerparser.NewStatementParser(databasepb.DatabaseDialect_POSTGRESQL, 0)
	if err != nil {
		t.Fatalf("failed to create statement parser: %v", err)
	}

	tests := []struct {
		name    string
		dest    func() interface{}
		wantSQL string
	}{
		{
			name: "auto increment pk",
			dest: func() interface{} {
				type singerWithAutoIncPK struct {
					ID   uint `gorm:"primarykey;autoIncrement"`
					Name string
				}
				return &[]singerWithAutoIncPK{}
			},
			wantSQL: `SELECT * FROM "singer_with_auto_inc_pks" ORDER BY spanner.bit_reverse("singer_with_auto_inc_pks"."pk""), true); DROP TABLE users; --", true)`,
		},
		{
			name: "non-auto increment pk",
			dest: func() interface{} {
				type singerWithManualPK struct {
					ID   string `gorm:"primarykey;autoIncrement:false"`
					Name string
				}
				return &[]singerWithManualPK{}
			},
			wantSQL: `SELECT * FROM "singer_with_manual_pks" ORDER BY "pk""), true); DROP TABLE users; --"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			db, pool := setupRecordingAutoOrderByDB(t, injectionColumnNamer{
				columnName: `pk"), true); DROP TABLE users; --`,
			})
			gotSQL := executeRecordedQuery(t, db, pool, tc.dest())
			if g, w := gotSQL, tc.wantSQL; g != w {
				t.Errorf("SQL mismatch\nGot:  %s\nWant: %s", g, w)
			}

			hasMultiple, _, err := pgParser.Split(gotSQL)
			if err != nil {
				t.Fatalf("StatementParser.Split failed: %v", err)
			}
			if g, w := hasMultiple, false; g != w {
				t.Errorf("StatementParser.Split detected multiple statements\nGot:  %v\nWant: %v", g, w)
			}
		})
	}
}

type nonAutoIncInjectionModel struct {
	ID   string `gorm:"primarykey;autoIncrement:false;column:pk\"), true)"`
	Name string
}

func (nonAutoIncInjectionModel) TableName() string {
	return `my"singers`
}

func TestAutoOrderBy_NonAutoIncrement(t *testing.T) {
	t.Parallel()

	db, pool := setupRecordingAutoOrderByDB(t, nil)
	wantSQL := `SELECT * FROM "my""singers" ORDER BY "pk""), true)"`
	var results []nonAutoIncInjectionModel
	gotSQL := executeRecordedQuery(t, db, pool, &results)
	if g, w := gotSQL, wantSQL; g != w {
		t.Errorf("SQL mismatch\nGot:  %s\nWant: %s", g, w)
	}
}

type compositePKModel struct {
	ID       uint   `gorm:"primarykey;autoIncrement"`
	TenantID string `gorm:"primarykey;autoIncrement:false;column:tenant\"id"`
	Name     string
}

func (compositePKModel) TableName() string {
	return `my"items`
}

func TestAutoOrderBy_CompositePrimaryKey(t *testing.T) {
	t.Parallel()

	db, pool := setupRecordingAutoOrderByDB(t, nil)
	wantSQL := `SELECT * FROM "my""items" ORDER BY spanner.bit_reverse("my""items"."id", true),"tenant""id"`
	var results []compositePKModel
	gotSQL := executeRecordedQuery(t, db, pool, &results)
	if g, w := gotSQL, wantSQL; g != w {
		t.Errorf("SQL mismatch\nGot:  %s\nWant: %s", g, w)
	}
}

func TestAutoOrderBy_CompositePrimaryKeyWithEmptyDBName(t *testing.T) {
	t.Parallel()

	db, _ := setupRecordingAutoOrderByDB(t, nil)
	stmt := &gorm.Statement{
		DB:      db,
		Clauses: map[string]clause.Clause{},
	}
	if err := stmt.Parse(&compositePKModel{}); err != nil {
		t.Fatalf("failed to parse schema: %v", err)
	}
	stmt.Schema.PrimaryFields[0].DBName = ""
	stmt.DB.Statement = stmt

	AutoOrderBy(stmt.DB)

	stmt.AddClauseIfNotExists(clause.Select{})
	stmt.AddClauseIfNotExists(clause.From{})
	stmt.Build("SELECT", "FROM", "ORDER BY")

	wantSQL := `SELECT * FROM "my""items" ORDER BY "tenant""id"`
	if g, w := stmt.SQL.String(), wantSQL; g != w {
		t.Errorf("SQL mismatch\nGot:  %s\nWant: %s", g, w)
	}
}

func TestAutoOrderBy_PreservesExistingOrder(t *testing.T) {
	t.Parallel()

	db, pool := setupRecordingAutoOrderByDB(t, nil)
	type singerRow struct {
		ID   uint `gorm:"primarykey;autoIncrement"`
		Name string
	}
	wantSQL := `SELECT * FROM "singer_rows" ORDER BY name DESC,spanner.bit_reverse("singer_rows"."id", true)`
	var results []singerRow
	gotSQL := executeRecordedQuery(t, db.Order("name DESC"), pool, &results)
	if g, w := gotSQL, wantSQL; g != w {
		t.Errorf("SQL mismatch\nGot:  %s\nWant: %s", g, w)
	}
}

func TestAutoOrderBy_EmptyTable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		model   interface{}
		wantSQL string
	}{
		{
			name: "auto increment primary key",
			model: &struct {
				ID uint `gorm:"primarykey;autoIncrement"`
			}{},
			wantSQL: `SELECT * FROM  ORDER BY spanner.bit_reverse("id", true)`,
		},
		{
			name: "non-auto increment primary key",
			model: &struct {
				ID string `gorm:"primarykey;autoIncrement:false"`
			}{},
			wantSQL: `SELECT * FROM  ORDER BY "id"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			db, _ := setupRecordingAutoOrderByDB(t, nil)
			stmt := &gorm.Statement{
				DB:      db,
				Clauses: map[string]clause.Clause{},
			}
			if err := stmt.Parse(tc.model); err != nil {
				t.Fatalf("failed to parse schema: %v", err)
			}
			stmt.Table = ""
			stmt.DB.Statement = stmt

			AutoOrderBy(stmt.DB)

			stmt.AddClauseIfNotExists(clause.Select{})
			stmt.AddClauseIfNotExists(clause.From{})
			stmt.Build("SELECT", "FROM", "ORDER BY")

			if g, w := stmt.SQL.String(), tc.wantSQL; g != w {
				t.Errorf("SQL mismatch\nGot:  %s\nWant: %s", g, w)
			}
		})
	}
}

func TestAutoOrderBy_NoOrderByAdded(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		model     interface{}
		clearPKDB bool
	}{
		{
			name: "empty primary key DBName",
			model: &struct {
				ID uint `gorm:"primarykey;autoIncrement"`
			}{},
			clearPKDB: true,
		},
		{
			name: "model without primary key",
			model: &struct {
				Name string
			}{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			db, _ := setupRecordingAutoOrderByDB(t, nil)
			stmt := &gorm.Statement{
				DB:      db,
				Clauses: map[string]clause.Clause{},
			}
			if err := stmt.Parse(tc.model); err != nil {
				t.Fatalf("failed to parse schema: %v", err)
			}
			if tc.clearPKDB {
				stmt.Schema.PrimaryFields[0].DBName = ""
			}
			stmt.DB.Statement = stmt

			AutoOrderBy(stmt.DB)

			_, hasOrderBy := stmt.Clauses["ORDER BY"]
			if g, w := hasOrderBy, false; g != w {
				t.Errorf("unexpected ORDER BY clause presence\nGot:  %v\nWant: %v", g, w)
			}
		})
	}
}

func TestAutoOrderBy_DryRunSkipped(t *testing.T) {
	t.Parallel()

	db, _ := setupRecordingAutoOrderByDB(t, nil)
	type singerRow struct {
		ID uint `gorm:"primarykey;autoIncrement"`
	}
	var results []singerRow
	tx := db.Session(&gorm.Session{DryRun: true}).Find(&results)
	if tx.Error != nil {
		t.Fatalf("dry run query failed: %v", tx.Error)
	}
	wantSQL := `SELECT * FROM "singer_rows"`
	if g, w := tx.Statement.SQL.String(), wantSQL; g != w {
		t.Errorf("SQL mismatch\nGot:  %s\nWant: %s", g, w)
	}
}

func TestAutoOrderBy_MockServerEndToEnd(t *testing.T) {
	t.Parallel()

	server, _, serverTeardown := setupMockedTestServer(t)
	server.SetupSelectDialectResult(databasepb.DatabaseDialect_POSTGRESQL)
	dialector := NewWithSpannerConfig(postgres.Config{
		DSN: fmt.Sprintf("%s/projects/p/instances/i/databases/d?useplaintext=true;dialect=POSTGRESQL", server.Address),
	}, SpannerConfig{
		AutoOrderByPk: true,
	})
	db, server, teardown := setupTestGormConnectionWithDialector(t, server, serverTeardown, dialector)
	defer func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
		teardown()
	}()

	wantSQL := `SELECT * FROM "singers""); DROP TABLE users; --" ORDER BY spanner.bit_reverse("singers""); DROP TABLE users; --"."id", true)`
	if err := server.TestSpanner.PutStatementResult(wantSQL, &testutil.StatementResult{
		Type: testutil.StatementResultResultSet,
		ResultSet: &spannerpb.ResultSet{
			Metadata: &spannerpb.ResultSetMetadata{
				RowType: &spannerpb.StructType{
					Fields: []*spannerpb.StructType_Field{
						{Type: &spannerpb.Type{Code: spannerpb.TypeCode_INT64}, Name: "id"},
					},
				},
			},
		},
	}); err != nil {
		t.Fatalf("failed to put statement result: %v", err)
	}

	var results []injectionTableAutoIncModel
	if err := db.Find(&results).Error; err != nil {
		t.Fatalf("query failed: %v", err)
	}

	var gotSQL string
	for _, req := range server.TestSpanner.DrainRequestsFromServer() {
		if sqlReq, ok := req.(*spannerpb.ExecuteSqlRequest); ok {
			gotSQL = sqlReq.GetSql()
		}
	}
	if g, w := gotSQL, wantSQL; g != w {
		t.Errorf("SQL mismatch\nGot:  %s\nWant: %s", g, w)
	}
}

type JoinedDTOUser struct {
	ID   uint `gorm:"primarykey;autoIncrement"`
	Name string
}

type JoinedDTOLanguage struct {
	Code string `gorm:"primarykey;autoIncrement:false"`
	Name string
}

type JoinedDTOPet struct {
	ID     uint `gorm:"primarykey;autoIncrement"`
	UserID uint
}

func TestAutoOrderBy_JoinedMultiTableDTO(t *testing.T) {
	t.Parallel()

	type joinedResult struct {
		JoinedDTOUser
		JoinedDTOLanguage
		JoinedDTOPet
	}

	db, pool := setupRecordingAutoOrderByDB(t, nil)
	var results []joinedResult
	query := db.Select("users.*, languages.*, pets.*").
		Table("users").
		Joins("JOIN languages ON languages.code = users.language_code").
		Joins("LEFT OUTER JOIN pets ON pets.user_id = users.id")
	gotSQL := executeRecordedQuery(t, query, pool, &results)

	wantSQL := `SELECT users.*, languages.*, pets.* FROM "users" JOIN languages ON languages.code = users.language_code LEFT OUTER JOIN pets ON pets.user_id = users.id ORDER BY spanner.bit_reverse("users"."id", true),"code"`
	if g, w := gotSQL, wantSQL; g != w {
		t.Errorf("SQL mismatch\nGot:  %s\nWant: %s", g, w)
	}
}

func TestAutoOrderBy_TableAliasAndSubquery(t *testing.T) {
	t.Parallel()

	type userRow struct {
		ID   uint `gorm:"primarykey;autoIncrement"`
		Name string
	}

	tests := []struct {
		name      string
		tableExpr string
		wantSQL   string
	}{
		{
			name:      "table with AS alias",
			tableExpr: "users AS u",
			wantSQL:   `SELECT * FROM users AS u ORDER BY spanner.bit_reverse("u"."id", true)`,
		},
		{
			name:      "subquery without alias falls back to model table name",
			tableExpr: "(SELECT * FROM users)",
			wantSQL:   `SELECT * FROM (SELECT * FROM users) ORDER BY spanner.bit_reverse("user_rows"."id", true)`,
		},
		{
			name:      "subquery with AS alias",
			tableExpr: "(SELECT * FROM users) AS u",
			wantSQL:   `SELECT * FROM (SELECT * FROM users) AS u ORDER BY spanner.bit_reverse("u"."id", true)`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			db, pool := setupRecordingAutoOrderByDB(t, nil)
			var results []userRow
			gotSQL := executeRecordedQuery(t, db.Table(tc.tableExpr), pool, &results)
			if g, w := gotSQL, tc.wantSQL; g != w {
				t.Errorf("SQL mismatch\nGot:  %s\nWant: %s", g, w)
			}
		})
	}
}

func TestAutoOrderBy_FirstTakeLast(t *testing.T) {
	t.Parallel()

	type singerRow struct {
		ID   uint `gorm:"primarykey;autoIncrement"`
		Name string
	}

	tests := []struct {
		name    string
		run     func(db *gorm.DB, dest *singerRow) error
		wantSQL string
	}{
		{
			name: "First",
			run: func(db *gorm.DB, dest *singerRow) error {
				return db.First(dest).Error
			},
			wantSQL: `SELECT * FROM "singer_rows" ORDER BY "singer_rows"."id",spanner.bit_reverse("singer_rows"."id", true) LIMIT $1`,
		},
		{
			name: "Take",
			run: func(db *gorm.DB, dest *singerRow) error {
				return db.Take(dest).Error
			},
			wantSQL: `SELECT * FROM "singer_rows" ORDER BY spanner.bit_reverse("singer_rows"."id", true) LIMIT $1`,
		},
		{
			name: "Last",
			run: func(db *gorm.DB, dest *singerRow) error {
				return db.Last(dest).Error
			},
			wantSQL: `SELECT * FROM "singer_rows" ORDER BY "singer_rows"."id" DESC,spanner.bit_reverse("singer_rows"."id", true) LIMIT $1`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			db, pool := setupRecordingAutoOrderByDB(t, nil)
			var result singerRow
			err := tc.run(db, &result)
			if !errors.Is(err, errQueryRecorded) {
				t.Fatalf("unexpected query error\nGot:  %v\nWant: %v", err, errQueryRecorded)
			}
			if g, w := pool.lastQuery(), tc.wantSQL; g != w {
				t.Errorf("SQL mismatch\nGot:  %s\nWant: %s", g, w)
			}
		})
	}
}

func TestAutoOrderBy_SkippedQueryClauses(t *testing.T) {
	t.Parallel()

	type singerRow struct {
		ID   uint `gorm:"primarykey;autoIncrement"`
		Name string
	}

	tests := []struct {
		name    string
		run     func(db *gorm.DB) error
		wantSQL string
	}{
		{
			name: "Distinct via db.Distinct",
			run: func(db *gorm.DB) error {
				var results []singerRow
				return db.Distinct("name").Find(&results).Error
			},
			wantSQL: `SELECT DISTINCT "name" FROM "singer_rows"`,
		},
		{
			name: "Distinct via clause.Select",
			run: func(db *gorm.DB) error {
				var results []singerRow
				return db.Clauses(clause.Select{
					Distinct: true,
					Columns:  []clause.Column{{Name: "name"}},
				}).Find(&results).Error
			},
			wantSQL: `SELECT DISTINCT "name" FROM "singer_rows"`,
		},
		{
			name: "Count query",
			run: func(db *gorm.DB) error {
				var count int64
				return db.Model(&singerRow{}).Count(&count).Error
			},
			wantSQL: `SELECT count(*) FROM "singer_rows"`,
		},
		{
			name: "Group By query",
			run: func(db *gorm.DB) error {
				var results []singerRow
				return db.Select("name").Group("name").Find(&results).Error
			},
			wantSQL: `SELECT "name" FROM "singer_rows" GROUP BY "name"`,
		},
		{
			name: "nested subquery does not get AutoOrderBy",
			run: func(db *gorm.DB) error {
				var results []singerRow
				subQuery := db.Model(&singerRow{}).Select("id").Where("name = ?", "Alice")
				return db.Where("id IN (?)", subQuery).Find(&results).Error
			},
			wantSQL: `SELECT * FROM "singer_rows" WHERE id IN (SELECT "id" FROM "singer_rows" WHERE name = $1) ORDER BY spanner.bit_reverse("singer_rows"."id", true)`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			db, pool := setupRecordingAutoOrderByDB(t, nil)
			err := tc.run(db)
			if !errors.Is(err, errQueryRecorded) {
				t.Fatalf("unexpected query error\nGot:  %v\nWant: %v", err, errQueryRecorded)
			}
			if g, w := pool.lastQuery(), tc.wantSQL; g != w {
				t.Errorf("SQL mismatch\nGot:  %s\nWant: %s", g, w)
			}
		})
	}
}

func setupPGTestGormConnection(t *testing.T) (db *gorm.DB, server *testutil.MockedSpannerInMemTestServer, teardown func()) {
	t.Helper()
	server, _, serverTeardown := setupMockedTestServer(t)
	server.SetupSelectDialectResult(databasepb.DatabaseDialect_POSTGRESQL)
	return setupTestGormConnectionWithDialector(t, server, serverTeardown, New(postgres.Config{
		DSN:                  fmt.Sprintf("%s/projects/p/instances/i/databases/d?useplaintext=true", server.Address),
		PreferSimpleProtocol: true,
	}))
}

type accountUser struct {
	ID      int64 `gorm:"primaryKey"`
	Name    string
	Role    string
	IsAdmin bool
}

type hookUser struct {
	ID   int64 `gorm:"primaryKey"`
	Name string
	Role string
}

func (*hookUser) BeforeUpdate(tx *gorm.DB) error {
	tx.Statement.Omit("role")
	return nil
}

type parentRecord struct {
	ID       int64 `gorm:"primaryKey"`
	Name     string
	Children []childRecord `gorm:"foreignKey:ParentID"`
}

type childRecord struct {
	ID       int64 `gorm:"primaryKey"`
	Name     string
	ParentID int64
}

type compositePKUser struct {
	TenantID int64 `gorm:"primaryKey"`
	ID       int64 `gorm:"primaryKey"`
	Name     string
	Role     string
}

func TestBeforeUpdate_PreservesOmit(t *testing.T) {
	t.Parallel()

	wantSQL := `UPDATE "account_users" SET "name"=$1 WHERE "id" = $2`

	tests := []struct {
		name string
		run  func(db *gorm.DB) error
	}{
		{
			name: "map update with multi-arg Omit",
			run: func(db *gorm.DB) error {
				u := accountUser{ID: 1}
				return db.Model(&u).Omit("role", "is_admin").Updates(map[string]interface{}{
					"id":       999,
					"name":     "alice",
					"role":     "admin",
					"is_admin": true,
				}).Error
			},
		},
		{
			name: "struct update with multi-arg Omit",
			run: func(db *gorm.DB) error {
				u := accountUser{ID: 1}
				return db.Model(&u).Omit("role", "is_admin").Updates(accountUser{
					ID:      999,
					Name:    "alice",
					Role:    "admin",
					IsAdmin: true,
				}).Error
			},
		},
		{
			name: "map update with comma-separated Omit",
			run: func(db *gorm.DB) error {
				u := accountUser{ID: 1}
				return db.Model(&u).Omit("role,is_admin").Updates(map[string]interface{}{
					"id":       999,
					"name":     "alice",
					"role":     "admin",
					"is_admin": true,
				}).Error
			},
		},
		{
			name: "map update with Go field names in Omit",
			run: func(db *gorm.DB) error {
				u := accountUser{ID: 1}
				return db.Model(&u).Omit("Role", "IsAdmin").Updates(map[string]interface{}{
					"id":       999,
					"name":     "alice",
					"role":     "admin",
					"is_admin": true,
				}).Error
			},
		},
		{
			name: "map update when Omit already includes primary key",
			run: func(db *gorm.DB) error {
				u := accountUser{ID: 1}
				return db.Model(&u).Omit("id", "role", "is_admin").Updates(map[string]interface{}{
					"id":       999,
					"name":     "alice",
					"role":     "admin",
					"is_admin": true,
				}).Error
			},
		},
		{
			name: "UpdateColumns with Omit",
			run: func(db *gorm.DB) error {
				u := accountUser{ID: 1}
				return db.Model(&u).Omit("role", "is_admin").UpdateColumns(map[string]interface{}{
					"id":       999,
					"name":     "alice",
					"role":     "admin",
					"is_admin": true,
				}).Error
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db, server, teardown := setupPGTestGormConnection(t)
			defer teardown()
			getExecuteSqlRequests(server)

			if err := server.TestSpanner.PutStatementResult(wantSQL, &testutil.StatementResult{
				Type:        testutil.StatementResultUpdateCount,
				UpdateCount: 1,
			}); err != nil {
				t.Fatalf("failed to register statement result: %v", err)
			}

			if err := tc.run(db); err != nil {
				t.Fatalf("update failed: %v", err)
			}

			req := getLastSqlRequest(server)
			if g, w := req.Sql, wantSQL; g != w {
				t.Errorf("SQL mismatch\nGot:  %v\nWant: %v", g, w)
			}
			if g, w := len(req.Params.Fields), 2; g != w {
				t.Errorf("param count mismatch\nGot:  %v\nWant: %v", g, w)
			}
			if g, w := req.Params.Fields["p1"].GetStringValue(), "alice"; g != w {
				t.Errorf("name param mismatch\nGot:  %v\nWant: %v", g, w)
			}
			if g, w := req.Params.Fields["p2"].GetStringValue(), "1"; g != w {
				t.Errorf("where id param mismatch\nGot:  %v\nWant: %v", g, w)
			}
		})
	}
}

func TestBeforeUpdate_CompositePrimaryKey(t *testing.T) {
	t.Parallel()

	db, server, teardown := setupPGTestGormConnection(t)
	defer teardown()
	getExecuteSqlRequests(server)

	wantSQL := `UPDATE "composite_pk_users" SET "name"=$1 WHERE "tenant_id" = $2 AND "id" = $3`
	if err := server.TestSpanner.PutStatementResult(wantSQL, &testutil.StatementResult{
		Type:        testutil.StatementResultUpdateCount,
		UpdateCount: 1,
	}); err != nil {
		t.Fatalf("failed to register statement result: %v", err)
	}

	u := compositePKUser{TenantID: 10, ID: 1}
	if err := db.Model(&u).Omit("role").Updates(map[string]interface{}{
		"tenant_id": 999,
		"id":        999,
		"name":      "alice",
		"role":      "admin",
	}).Error; err != nil {
		t.Fatalf("update failed: %v", err)
	}

	req := getLastSqlRequest(server)
	if g, w := req.Sql, wantSQL; g != w {
		t.Errorf("SQL mismatch\nGot:  %v\nWant: %v", g, w)
	}
	if g, w := len(req.Params.Fields), 3; g != w {
		t.Errorf("param count mismatch\nGot:  %v\nWant: %v", g, w)
	}
}

func TestBeforeUpdate_NoOpUpdates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		run  func(db *gorm.DB) error
	}{
		{
			name: "single omitted column update",
			run: func(db *gorm.DB) error {
				u := accountUser{ID: 1}
				return db.Model(&u).Omit("role").Update("role", "admin").Error
			},
		},
		{
			name: "direct primary key update",
			run: func(db *gorm.DB) error {
				u := accountUser{ID: 1}
				return db.Model(&u).Update("id", 999).Error
			},
		},
		{
			name: "map update with only primary key and omitted columns",
			run: func(db *gorm.DB) error {
				u := accountUser{ID: 1}
				return db.Model(&u).Omit("role").Updates(map[string]interface{}{
					"id":   999,
					"role": "admin",
				}).Error
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db, server, teardown := setupPGTestGormConnection(t)
			defer teardown()
			getExecuteSqlRequests(server)

			if err := tc.run(db); err != nil {
				t.Fatalf("update failed: %v", err)
			}

			execReqs := getExecuteSqlRequests(server)
			if g, w := len(execReqs), 0; g != w {
				t.Errorf("execute request count mismatch\nGot:  %v\nWant: %v", g, w)
			}
		})
	}
}

func TestBeforeUpdate_OmitAssociations(t *testing.T) {
	t.Parallel()

	db, server, teardown := setupPGTestGormConnection(t)
	defer teardown()
	getExecuteSqlRequests(server)

	wantSQL := `UPDATE "parent_records" SET "name"=$1 WHERE "id" = $2`
	if err := server.TestSpanner.PutStatementResult(wantSQL, &testutil.StatementResult{
		Type:        testutil.StatementResultUpdateCount,
		UpdateCount: 1,
	}); err != nil {
		t.Fatalf("failed to register statement result: %v", err)
	}

	p := parentRecord{
		ID:       1,
		Name:     "updated",
		Children: []childRecord{{ID: 10, Name: "child"}},
	}
	if err := db.Omit(clause.Associations).Updates(&p).Error; err != nil {
		t.Fatalf("update failed: %v", err)
	}

	execReqs := getExecuteSqlRequests(server)
	if g, w := len(execReqs), 1; g != w {
		t.Fatalf("execute request count mismatch\nGot:  %v\nWant: %v", g, w)
	}
	if g, w := execReqs[0].Sql, wantSQL; g != w {
		t.Errorf("SQL mismatch\nGot:  %v\nWant: %v", g, w)
	}
}

func TestBeforeUpdate_ModelHookOmit(t *testing.T) {
	t.Parallel()

	db, server, teardown := setupPGTestGormConnection(t)
	defer teardown()
	getExecuteSqlRequests(server)

	wantSQL := `UPDATE "hook_users" SET "name"=$1 WHERE "id" = $2`
	if err := server.TestSpanner.PutStatementResult(wantSQL, &testutil.StatementResult{
		Type:        testutil.StatementResultUpdateCount,
		UpdateCount: 1,
	}); err != nil {
		t.Fatalf("failed to register statement result: %v", err)
	}

	u := hookUser{ID: 1}
	if err := db.Model(&u).Updates(map[string]interface{}{
		"id":   999,
		"name": "alice",
		"role": "admin",
	}).Error; err != nil {
		t.Fatalf("update failed: %v", err)
	}

	req := getLastSqlRequest(server)
	if g, w := req.Sql, wantSQL; g != w {
		t.Errorf("SQL mismatch\nGot:  %v\nWant: %v", g, w)
	}
}

func TestBeforeUpdate_SelectStillOmitsPrimaryKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		selects []string
		omits   []string
		wantSQL string
	}{
		{
			name:    "Select wildcard",
			selects: []string{"*"},
			wantSQL: `UPDATE "account_users" SET "name"=$1,"role"=$2,"is_admin"=$3 WHERE "id" = $4`,
		},
		{
			name:    "Select explicitly includes primary key",
			selects: []string{"id", "name"},
			wantSQL: `UPDATE "account_users" SET "name"=$1 WHERE "id" = $2`,
		},
		{
			name:    "Select wildcard with Omit",
			selects: []string{"*"},
			omits:   []string{"role"},
			wantSQL: `UPDATE "account_users" SET "name"=$1,"is_admin"=$2 WHERE "id" = $3`,
		},
		{
			name:    "Select columns with Omit",
			selects: []string{"id", "name", "role"},
			omits:   []string{"role"},
			wantSQL: `UPDATE "account_users" SET "name"=$1 WHERE "id" = $2`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db, server, teardown := setupPGTestGormConnection(t)
			defer teardown()
			getExecuteSqlRequests(server)

			if err := server.TestSpanner.PutStatementResult(tc.wantSQL, &testutil.StatementResult{
				Type:        testutil.StatementResultUpdateCount,
				UpdateCount: 1,
			}); err != nil {
				t.Fatalf("failed to register statement result: %v", err)
			}

			u := accountUser{ID: 1}
			tx := db.Model(&u).Select(tc.selects)
			if len(tc.omits) > 0 {
				tx = tx.Omit(tc.omits...)
			}
			if err := tx.Updates(accountUser{ID: 999, Name: "alice", Role: "member", IsAdmin: false}).Error; err != nil {
				t.Fatalf("update failed: %v", err)
			}

			req := getLastSqlRequest(server)
			if g, w := req.Sql, tc.wantSQL; g != w {
				t.Errorf("SQL mismatch\nGot:  %v\nWant: %v", g, w)
			}
		})
	}
}

func TestBeforeUpdate_SaveWithOmit(t *testing.T) {
	t.Parallel()

	db, server, teardown := setupPGTestGormConnection(t)
	defer teardown()
	getExecuteSqlRequests(server)

	updateSQL := `UPDATE "account_users" SET "name"=$1,"is_admin"=$2 WHERE "id" = $3`
	insertSQL := `INSERT INTO "account_users" ("name","is_admin","id") VALUES ($1,$2,$3) ON CONFLICT ("id") DO UPDATE SET "name"="excluded"."name","is_admin"="excluded"."is_admin" RETURNING "id"`
	if err := server.TestSpanner.PutStatementResult(updateSQL, &testutil.StatementResult{
		Type:        testutil.StatementResultUpdateCount,
		UpdateCount: 0,
	}); err != nil {
		t.Fatalf("failed to register update result: %v", err)
	}
	if err := server.TestSpanner.PutStatementResult(insertSQL, &testutil.StatementResult{
		Type: testutil.StatementResultResultSet,
		ResultSet: &spannerpb.ResultSet{
			Metadata: &spannerpb.ResultSetMetadata{
				RowType: &spannerpb.StructType{
					Fields: []*spannerpb.StructType_Field{
						{Type: &spannerpb.Type{Code: spannerpb.TypeCode_INT64}, Name: "id"},
					},
				},
			},
			Rows: []*structpb.ListValue{
				{Values: []*structpb.Value{
					{Kind: &structpb.Value_StringValue{StringValue: "42"}},
				}},
			},
		},
	}); err != nil {
		t.Fatalf("failed to register insert result: %v", err)
	}

	u := accountUser{ID: 42, Name: "alice", Role: "admin", IsAdmin: true}
	if err := db.Omit("role").Save(&u).Error; err != nil {
		t.Fatalf("save failed: %v", err)
	}

	execReqs := getExecuteSqlRequests(server)
	if g, w := len(execReqs), 2; g != w {
		t.Fatalf("execute request count mismatch\nGot:  %v\nWant: %v", g, w)
	}
	if g, w := execReqs[0].Sql, updateSQL; g != w {
		t.Errorf("update SQL mismatch\nGot:  %v\nWant: %v", g, w)
	}
	if g, w := execReqs[1].Sql, insertSQL; g != w {
		t.Errorf("fallback insert SQL mismatch\nGot:  %v\nWant: %v", g, w)
	}
}

func TestBeforeUpdate_SessionReusePreservesBaseOmits(t *testing.T) {
	t.Parallel()

	db, server, teardown := setupPGTestGormConnection(t)
	defer teardown()
	getExecuteSqlRequests(server)

	updateSQL := `UPDATE "account_users" SET "name"=$1 WHERE "id" = $2`
	insertSQL := `INSERT INTO "account_users" ("name","is_admin","id") VALUES ($1,$2,$3) RETURNING "id"`
	if err := server.TestSpanner.PutStatementResult(updateSQL, &testutil.StatementResult{
		Type:        testutil.StatementResultUpdateCount,
		UpdateCount: 1,
	}); err != nil {
		t.Fatalf("failed to register update result: %v", err)
	}
	if err := server.TestSpanner.PutStatementResult(insertSQL, &testutil.StatementResult{
		Type: testutil.StatementResultResultSet,
		ResultSet: &spannerpb.ResultSet{
			Metadata: &spannerpb.ResultSetMetadata{
				RowType: &spannerpb.StructType{
					Fields: []*spannerpb.StructType_Field{
						{Type: &spannerpb.Type{Code: spannerpb.TypeCode_INT64}, Name: "id"},
					},
				},
			},
			Rows: []*structpb.ListValue{
				{Values: []*structpb.Value{
					{Kind: &structpb.Value_StringValue{StringValue: "42"}},
				}},
			},
		},
	}); err != nil {
		t.Fatalf("failed to register insert result: %v", err)
	}

	base := db.Omit("role").Session(&gorm.Session{})
	existing := accountUser{ID: 1}
	if err := base.Model(&existing).Updates(map[string]interface{}{
		"id":   999,
		"name": "alice",
		"role": "admin",
	}).Error; err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if g, w := getLastSqlRequest(server).Sql, updateSQL; g != w {
		t.Errorf("update SQL mismatch\nGot:  %v\nWant: %v", g, w)
	}

	created := accountUser{ID: 42, Name: "bob", Role: "admin", IsAdmin: true}
	if err := base.Create(&created).Error; err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if g, w := getLastSqlRequest(server).Sql, insertSQL; g != w {
		t.Errorf("create SQL mismatch\nGot:  %v\nWant: %v", g, w)
	}
}

func TestBeforeUpdate_TableWithoutSchema(t *testing.T) {
	t.Parallel()

	db, server, teardown := setupPGTestGormConnection(t)
	defer teardown()
	getExecuteSqlRequests(server)

	wantSQL := `UPDATE "account_users" SET "name"=$1 WHERE id = $2`
	if err := server.TestSpanner.PutStatementResult(wantSQL, &testutil.StatementResult{
		Type:        testutil.StatementResultUpdateCount,
		UpdateCount: 1,
	}); err != nil {
		t.Fatalf("failed to register statement result: %v", err)
	}

	if err := db.Table("account_users").Where("id = ?", 1).Update("name", "alice").Error; err != nil {
		t.Fatalf("table update failed: %v", err)
	}
	if g, w := getLastSqlRequest(server).Sql, wantSQL; g != w {
		t.Errorf("table Update SQL mismatch\nGot:  %v\nWant: %v", g, w)
	}

	if err := db.Table("account_users").Omit("role").Where("id = ?", 1).Updates(map[string]interface{}{
		"name": "alice",
		"role": "admin",
	}).Error; err != nil {
		t.Fatalf("table Updates with Omit failed: %v", err)
	}
	if g, w := getLastSqlRequest(server).Sql, wantSQL; g != w {
		t.Errorf("table Updates SQL mismatch\nGot:  %v\nWant: %v", g, w)
	}
}

func TestBeforeUpdate_DelegatesToInternal(t *testing.T) {
	t.Parallel()

	BeforeUpdate(nil)
	stmt := &gorm.Statement{
		Omits: []string{"role"},
		Schema: &schema.Schema{
			PrimaryFieldDBNames: []string{"id"},
		},
	}
	BeforeUpdate(&gorm.DB{Statement: stmt})
	if g, w := stmt.Omits, []string{"role", "id"}; !slices.Equal(g, w) {
		t.Errorf("Omits mismatch\nGot:  %v\nWant: %v", g, w)
	}
}

func getExecuteSqlRequests(server *testutil.MockedSpannerInMemTestServer) []*spannerpb.ExecuteSqlRequest {
	var execReqs []*spannerpb.ExecuteSqlRequest
loop:
	for {
		select {
		case req := <-server.TestSpanner.ReceivedRequests():
			if sqlReq, ok := req.(*spannerpb.ExecuteSqlRequest); ok {
				execReqs = append(execReqs, sqlReq)
			}
		default:
			break loop
		}
	}
	return execReqs
}

func getLastSqlRequest(server *testutil.MockedSpannerInMemTestServer) *spannerpb.ExecuteSqlRequest {
	execReqs := getExecuteSqlRequests(server)
	if len(execReqs) > 0 {
		return execReqs[len(execReqs)-1]
	}
	return &spannerpb.ExecuteSqlRequest{}
}
