package database

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/xml"
	"errors"
	"io"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func (r Runner) runSQL(ctx context.Context, conn Connection, statement string, affected bool) (Result, error) {
	switch conn.Kind {
	case "postgres":
		return r.runPostgres(ctx, conn.Address, statement, affected)
	case "mysql":
		return r.runMySQL(ctx, conn.Address, statement, affected)
	default:
		return r.runSQLite(ctx, conn.Address, statement, affected)
	}
}

var postgresAffected = regexp.MustCompile(`^(?:INSERT \d+|UPDATE|DELETE|MERGE|COPY|MOVE|FETCH|SELECT) (\d+)$`)

func (r Runner) runPostgres(ctx context.Context, address, statement string, affected bool) (Result, error) {
	if strings.HasPrefix(strings.TrimSpace(statement), "\\") {
		return Result{}, errors.New("enter SQL instead of a psql console command")
	}
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Fragment != "" {
		return Result{}, errors.New("use a PostgreSQL connection URL")
	}
	env := []string{"PGCLIENTENCODING=UTF8"}
	if u.User != nil {
		if password, set := u.User.Password(); set {
			env = append(env, "PGPASSWORD="+password)
			u.User = url.User(u.User.Username())
		}
	}
	params, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return Result{}, errors.New("invalid PostgreSQL URL parameters")
	}
	if params.Has("password") {
		env = append(env, "PGPASSWORD="+params.Get("password"))
		params.Del("password")
		u.RawQuery = params.Encode()
	}
	args := []string{"-X", "-w", "--csv", "--pset=footer=off", "--pset=pager=off", "--set=ON_ERROR_STOP=1", "--dbname=" + u.String()}
	if !affected {
		args = append(args, "--quiet")
	}
	out, err := r.runClient(ctx, "postgres", "", env, append(args, "--command="+statement))
	if err != nil {
		return Result{}, err
	}
	if affected {
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if parts := postgresAffected.FindStringSubmatch(strings.TrimSpace(line)); len(parts) > 1 {
				return affectedResult(parts[1])
			}
		}
		return Result{}, nil
	}
	reader := csv.NewReader(bytes.NewReader(out))
	reader.FieldsPerRecord = -1
	columns, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return Result{}, nil
	}
	if err != nil {
		return Result{}, err
	}
	if len(columns) > maxColumns {
		return Result{}, errors.New("the query returned too many columns")
	}
	result := rowResult{Result: Result{Columns: columns}}
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Result{}, err
		}
		if len(record) != len(columns) {
			return Result{}, errors.New("run one PostgreSQL result set at a time")
		}
		row := make([]any, len(record))
		for i, value := range record {
			row[i] = safeText(value)
		}
		if !result.add(row) {
			break
		}
	}
	return result.Result, nil
}

func (r Runner) runSQLite(ctx context.Context, address, statement string, affected bool) (Result, error) {
	path, err := sqlitePath(address)
	if err != nil {
		return Result{}, err
	}
	input := statement + "\n;\n"
	if affected {
		input += "SELECT changes() AS asu_affected;\n"
	}
	out, err := r.runClient(ctx, "sqlite", input, nil, []string{"-batch", "-bail", "-safe", "-json", "-init", os.DevNull, path})
	if err != nil || len(bytes.TrimSpace(out)) == 0 {
		return Result{}, err
	}
	decoder := newJSONDecoder(out)
	var rows []documentRow
	for {
		var batch []documentRow
		err := decoder.Decode(&batch)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Result{}, err
		}
		rows = batch
	}
	if affected {
		if len(rows) == 1 && len(rows[0]) == 1 && rows[0][0].key == "asu_affected" {
			return affectedResult(string(rows[0][0].value))
		}
		return Result{}, errors.New("SQLite returned no affected-row count")
	}
	return documentsResult(rows, false), nil
}

type mysqlResult struct {
	Rows []struct {
		Fields []struct {
			Name string `xml:"name,attr"`
			Nil  bool   `xml:"http://www.w3.org/2001/XMLSchema-instance nil,attr"`
			Text string `xml:",chardata"`
		} `xml:"field"`
	} `xml:"row"`
}

func (r Runner) runMySQL(ctx context.Context, address, statement string, affected bool) (Result, error) {
	u, err := mysqlURL(address)
	if err != nil {
		return Result{}, err
	}
	args := []string{"--no-defaults", "--batch", "--binary-mode", "--local-infile=0", "--xml", "--default-character-set=utf8mb4"}
	if u.Hostname() != "" {
		args = append(args, "--protocol=TCP", "--host="+u.Hostname())
	}
	if port := u.Port(); port != "" {
		args = append(args, "--port="+port)
	}
	if name := strings.TrimPrefix(u.Path, "/"); name != "" {
		args = append(args, "--database="+name)
	}
	var env []string
	if u.User != nil {
		args = append(args, "--user="+u.User.Username())
		if password, set := u.User.Password(); set {
			env = append(env, "MYSQL_PWD="+password)
		}
	}
	params := u.Query()
	for key, entries := range params {
		if len(entries) != 1 {
			return Result{}, errors.New("duplicate MySQL URL parameter")
		}
		value := entries[0]
		switch key {
		case "tls":
			modes := map[string]string{"true": "VERIFY_IDENTITY", "false": "DISABLED", "skip-verify": "REQUIRED", "preferred": "PREFERRED"}
			if modes[value] == "" {
				return Result{}, errors.New("unsupported MySQL TLS mode")
			}
			args = append(args, "--ssl-mode="+modes[value])
		case "charset":
			args = append(args, "--default-character-set="+value)
		default:
			return Result{}, errors.New("unsupported MySQL URL parameter: " + key)
		}
	}
	input := statement + "\n;\n"
	if affected {
		input += "SELECT ROW_COUNT() AS asu_affected;\n"
	}
	out, err := r.runClient(ctx, "mysql", input, env, args)
	if err != nil {
		return Result{}, err
	}
	decoder := xml.NewDecoder(bytes.NewReader(out))
	var data mysqlResult
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Result{}, err
		}
		if start, ok := token.(xml.StartElement); ok && start.Name.Local == "resultset" {
			data = mysqlResult{}
			if err := decoder.DecodeElement(&data, &start); err != nil {
				return Result{}, err
			}
		}
	}
	if affected {
		if len(data.Rows) == 1 && len(data.Rows[0].Fields) == 1 {
			return affectedResult(data.Rows[0].Fields[0].Text)
		}
		return Result{}, errors.New("MySQL returned no affected-row count")
	}
	var result rowResult
	for _, item := range data.Rows {
		if len(item.Fields) > maxColumns {
			return Result{}, errors.New("the query returned too many columns")
		}
		if len(result.Columns) == 0 {
			for _, field := range item.Fields {
				result.Columns = append(result.Columns, field.Name)
			}
		}
		row := make([]any, len(item.Fields))
		for i, field := range item.Fields {
			if !field.Nil {
				row[i] = safeText(field.Text)
			}
		}
		if !result.add(row) {
			break
		}
	}
	return result.Result, nil
}

func mysqlURL(address string) (*url.URL, error) {
	if strings.HasPrefix(strings.ToLower(address), "mysql://") {
		u, err := url.Parse(address)
		if err != nil || u.Hostname() == "" || u.Fragment != "" {
			return nil, errors.New("invalid MySQL connection URL")
		}
		return u, nil
	}
	index := strings.LastIndex(address, "@tcp(")
	if index < 0 {
		return nil, errors.New("use a MySQL URL or user:password@tcp(host:port)/database")
	}
	host, rest, ok := strings.Cut(address[index+5:], ")/")
	if !ok || host == "" {
		return nil, errors.New("invalid MySQL TCP DSN")
	}
	name, query, _ := strings.Cut(rest, "?")
	user, password, hasPassword := strings.Cut(address[:index], ":")
	u := &url.URL{Scheme: "mysql", Host: host, Path: "/" + name, RawQuery: query, User: url.User(user)}
	if hasPassword {
		u.User = url.UserPassword(user, password)
	}
	return u, nil
}

func affectedResult(text string) (Result, error) {
	count, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return Result{}, errors.New("invalid affected-row count")
	}
	if count < 0 {
		return Result{}, nil
	}
	return Result{Affected: &count}, nil
}
