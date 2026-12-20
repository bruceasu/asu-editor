package database

import (
	"encoding/csv"
	"net/url"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDatabaseScriptDirectivesAndSQLiteURL(t *testing.T) {
	path := filepath.ToSlash(filepath.Join(t.TempDir(), "demo # 測試.sqlite"))
	if runtime.GOOS == "windows" {
		path = "/" + path
	}
	address := (&url.URL{Scheme: "sqlite", Path: path}).String()
	script, err := ParseScript("\uFEFF-- Some notes\r\n-- @connect " + address + "\r\n-- @file Demo data.csv\r\n\r\nSELECT 'a' AS name")
	if err != nil || script.Format != "csv" || script.File != "Demo data.csv" || script.Query != "SELECT 'a' AS name" {
		t.Fatalf("script = %#v, %v", script, err)
	}
	actual, err := sqlitePath(script.Address)
	if err != nil || filepath.Base(actual) != "demo # 測試.sqlite" {
		t.Fatalf("SQLite URL path = %q, %v", actual, err)
	}
	if _, err := ParseScript("-- @connect redis://localhost\n-- @profile test\nGET demo"); err == nil {
		t.Fatal("ambiguous connection was accepted")
	}
}

func TestDatabaseResultFormats(t *testing.T) {
	result := Result{Columns: []string{"<label>"}, Rows: [][]any{{`<img src=x>"&`}, {nil}}}
	html, err := FormatResult(result, "html")
	if err != nil || strings.Contains(html, "<img") || !strings.Contains(html, "&lt;img src=x&gt;&#34;&amp;") {
		t.Fatalf("unexpected HTML output: %s, %v", html, err)
	}
	body, err := FormatResult(result, "csv")
	if err != nil || !strings.HasSuffix(body, "\"\"\r\n") {
		t.Fatalf("unexpected CSV: %q, %v", body, err)
	}
	rows, err := csv.NewReader(strings.NewReader(body)).ReadAll()
	if err != nil || len(rows) != 3 || rows[1][0] != result.Rows[0][0] || rows[2][0] != "" {
		t.Fatalf("CSV rows = %#v, %v", rows, err)
	}
}

func TestMySQLConnectionURL(t *testing.T) {
	u, err := mysqlURL("mysql://user:p%40ss%3Aword@[::1]/my%20db?tls=true")
	if err != nil {
		t.Fatal(err)
	}
	password, _ := u.User.Password()
	if u.User.Username() != "user" || password != "p@ss:word" || u.Hostname() != "::1" ||
		u.Path != "/my db" || u.Query().Get("tls") != "true" {
		t.Fatal("incorrectly decoded MySQL URL")
	}
	if got := mongoDatabaseFromAddress("mongodb://host1:27017,host2/my-db?replicaSet=rs0"); got != "my-db" {
		t.Fatalf("MongoDB URL database = %q", got)
	}
}
