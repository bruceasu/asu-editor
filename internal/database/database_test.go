package database

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSQLiteCRUD(t *testing.T) {
	binary := os.Getenv("ASU_TEST_SQLITE3")
	if binary == "" {
		var err error
		binary, err = exec.LookPath("sqlite3")
		if err != nil {
			t.Skip("sqlite3 CLI unavailable")
		}
		if err := exec.Command(binary, "-batch", "-safe", "-json", ":memory:", "SELECT 1").Run(); err != nil {
			t.Skip("sqlite3 CLI lacks -safe or -json")
		}
	}
	runner := Runner{Clients: map[string]Client{"sqlite": {Executable: binary}}}
	conn := Connection{Kind: "sqlite", Address: filepath.Join(t.TempDir(), "test # 空格.sqlite")}
	run := func(statement string, affected bool) Result {
		t.Helper()
		result, err := runner.Run(context.Background(), conn, statement, affected)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	run("CREATE TABLE demo (id INTEGER PRIMARY KEY, name TEXT)", false)
	result := run("INSERT INTO demo (id, name) VALUES (9007199254740993, 'Ada')", true)
	if result.Affected == nil || *result.Affected != 1 {
		t.Fatalf("insert = %+v", result)
	}
	result = run("UPDATE demo SET name = 'Grace' RETURNING id, name, NULL AS empty", false)
	if want := [][]any{{"9007199254740993", "Grace", nil}}; !reflect.DeepEqual(result.Rows, want) {
		t.Fatalf("update returning = %#v, want %#v", result.Rows, want)
	}
	result = run("DELETE FROM demo WHERE name = 'Grace'", true)
	if result.Affected == nil || *result.Affected != 1 || len(run("SELECT * FROM demo", false).Rows) != 0 {
		t.Fatalf("delete = %+v", result)
	}
	result = run("WITH RECURSIVE x(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM x WHERE n<1002) SELECT n FROM x", false)
	if len(result.Rows) != maxRows || !result.Truncated {
		t.Fatalf("returned %d rows, truncated = %v", len(result.Rows), result.Truncated)
	}
}

func TestRedisArguments(t *testing.T) {
	for _, input := range []string{`SET demo "hello world"`, `SET demo 'hello world'`, `["SET","demo","hello world"]`} {
		got, err := redisArguments(input)
		if want := []any{"SET", "demo", "hello world"}; err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: %v (%v), want %v", input, got, err, want)
		}
	}
	if _, err := redisArguments(`SET demo "hello`); err == nil {
		t.Fatal("an unterminated quote was accepted")
	}
}

func TestMongoGridUnionsFields(t *testing.T) {
	var rows []documentRow
	if err := json.Unmarshal([]byte(`[{"_id":9007199254740993,"nested":{"x":1}},{"name":"Ada"}]`), &rows); err != nil {
		t.Fatal(err)
	}
	result := documentsResult(rows, false)
	wantColumns := []string{"_id", "nested", "name"}
	wantRows := [][]any{{"9007199254740993", `{"x":1}`, nil}, {nil, nil, "Ada"}}
	if !reflect.DeepEqual(result.Columns, wantColumns) || !reflect.DeepEqual(result.Rows, wantRows) {
		t.Fatalf("unexpected MongoDB grid: %#v", result)
	}
}
