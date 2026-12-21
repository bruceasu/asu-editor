package database

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxRows        = 1000
	maxColumns     = 256
	maxCells       = 12000
	maxResultBytes = 4 << 20
)

type Connection struct {
	Kind     string `json:"kind" toml:"kind"`
	Address  string `json:"address" toml:"address"`
	Database string `json:"database" toml:"database"`
}

type Result struct {
	Columns   []string `json:"columns,omitempty"`
	Rows      [][]any  `json:"rows,omitempty"`
	Affected  *int64   `json:"affected,omitempty"`
	Text      string   `json:"text,omitempty"`
	Truncated bool     `json:"truncated,omitempty"`
}

func Supports(kind string) bool {
	switch kind {
	case "postgres", "mysql", "sqlite", "redis", "mongo":
		return true
	default:
		return false
	}
}

type Client struct {
	Executable string   `toml:"executable"`
	Args       []string `toml:"args"`
}

type Runner struct {
	Clients   map[string]Client
	Configure func(*exec.Cmd)
}

func (r Runner) Run(ctx context.Context, conn Connection, statement string, execOnly bool) (Result, error) {
	conn.Address = strings.TrimSpace(conn.Address)
	conn.Database = strings.TrimSpace(conn.Database)
	if conn.Kind == "" {
		conn.Kind = kindFromAddress(conn.Address)
	}
	if conn.Kind == "mongo" && conn.Database == "" {
		conn.Database = mongoDatabaseFromAddress(conn.Address)
	}
	switch {
	case !Supports(conn.Kind):
		return Result{}, errors.New("choose a database type")
	case conn.Address == "" || len(conn.Address) > 16<<10:
		return Result{}, errors.New("enter a valid connection address or SQLite path")
	case strings.TrimSpace(statement) == "":
		return Result{}, errors.New("enter a query or command")
	case execOnly && (conn.Kind == "redis" || conn.Kind == "mongo"):
		return Result{}, errors.New("affected-row mode is only available for SQL")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	switch conn.Kind {
	case "redis":
		return r.runRedis(ctx, conn.Address, statement)
	case "mongo":
		return r.runMongo(ctx, conn, statement)
	default:
		return r.runSQL(ctx, conn, statement, execOnly)
	}
}

type rowResult struct {
	Result
	bytes int
}

func (r *rowResult) add(row []any) bool {
	var size int
	for _, cell := range row {
		if s, ok := cell.(string); ok {
			size += len(s)
		}
	}
	if len(r.Rows) == maxRows || (len(r.Rows)+1)*len(row) > maxCells || r.bytes+size > maxResultBytes {
		r.Truncated = true
		return false
	}
	r.bytes += size
	r.Rows = append(r.Rows, row)
	return true
}

func cellValue(value any) any {
	switch v := value.(type) {
	case nil:
		return nil
	case string:
		return safeText(v)
	case []byte:
		return safeText(string(v))
	case time.Time:
		return v.Format(time.RFC3339Nano)
	case int, int32, int64, uint64, float32, float64, bool, json.Number:
		return fmt.Sprint(v)
	default:
		out, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprint(v)
		}
		return string(out)
	}
}

func safeText(value string) string {
	if !utf8.ValidString(value) || strings.ContainsRune(value, '\x00') {
		return "base64:" + base64.StdEncoding.EncodeToString([]byte(value))
	}
	return value
}
