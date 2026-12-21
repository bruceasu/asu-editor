package database

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"path/filepath"
	"strings"
)

type Script struct {
	Address  string
	Profile  string
	Database string
	Format   string
	File     string
	Affected bool
	Query    string
}

func ParseScript(source string) (Script, error) {
	source = strings.TrimPrefix(strings.ReplaceAll(source, "\r\n", "\n"), "\uFEFF")
	var script Script
	seen := make(map[string]bool)
	for _, line := range strings.Split(source, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			source = strings.TrimPrefix(strings.TrimPrefix(source, line), "\n")
			continue
		}
		var comment string
		var found bool
		for _, prefix := range []string{"--", "//", "#"} {
			if comment, found = strings.CutPrefix(trimmed, prefix); found {
				break
			}
		}
		if !found {
			break
		}
		source = strings.TrimPrefix(strings.TrimPrefix(source, line), "\n")
		comment = strings.TrimSpace(comment)
		index := strings.IndexAny(comment, " \t")
		key, value := comment, ""
		if index >= 0 {
			key, value = comment[:index], strings.TrimSpace(comment[index:])
		}
		switch key {
		case "@connect", "@profile", "@database", "@output", "@file", "@mode":
			if value == "" || seen[key] {
				return Script{}, fmt.Errorf("missing or repeated value for %s", key)
			}
			seen[key] = true
		default:
			continue
		}
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
			if value == "" {
				return Script{}, fmt.Errorf("missing value for %s", key)
			}
		}
		switch key {
		case "@connect":
			script.Address = value
		case "@profile":
			script.Profile = value
		case "@database":
			script.Database = value
		case "@output":
			script.Format = strings.ToLower(value)
		case "@file":
			script.File = value
		case "@mode":
			switch value {
			case "affected":
				script.Affected = true
			case "rows":
			default:
				return Script{}, errors.New("@mode must be rows or affected")
			}
		}
	}
	if (script.Address == "") == (script.Profile == "") {
		return Script{}, errors.New("add one @connect URL or @profile at the top of the document")
	}
	if script.Address != "" && !Supports(kindFromAddress(script.Address)) {
		return Script{}, errors.New("use a supported connection URL in @connect")
	}
	if script.Format == "" {
		switch strings.ToLower(filepath.Ext(script.File)) {
		case ".csv", ".json":
			script.Format = strings.ToLower(filepath.Ext(script.File)[1:])
		case ".txt":
			script.Format = "text"
		default:
			script.Format = "html"
		}
	}
	switch script.Format {
	case "html", "csv", "text", "json":
	default:
		return Script{}, errors.New("@output must be html, csv, text or json")
	}
	script.Query = strings.TrimSpace(source)
	if script.Query == "" {
		return Script{}, errors.New("enter a query or command after the directives")
	}
	return script, nil
}

func FormatResult(result Result, format string) (string, error) {
	if format == "json" {
		var data any = result
		if result.Text != "" && json.Valid([]byte(result.Text)) {
			data = json.RawMessage(result.Text)
		}
		body, err := json.MarshalIndent(data, "", "  ")
		return string(body) + "\n", err
	}
	if format == "text" && result.Text != "" {
		return strings.TrimRight(result.Text, "\n") + "\n", nil
	}
	columns, rows := result.Columns, result.Rows
	if len(columns) == 0 {
		switch {
		case result.Affected != nil:
			columns, rows = []string{"affected"}, [][]any{{*result.Affected}}
		case result.Text != "":
			columns, rows = []string{"result"}, [][]any{{result.Text}}
		default:
			columns, rows = []string{"status"}, [][]any{{"OK"}}
		}
	}
	var output strings.Builder
	switch format {
	case "html":
		output.WriteString("<!doctype html>\n<meta charset=\"utf-8\">\n<title>Database result</title>\n" +
			"<style>body{font:14px system-ui;margin:24px}table{border-collapse:collapse}th,td{border:1px solid #c7cdd6;padding:6px 10px;text-align:left;white-space:pre-wrap}th{background:#eef1f5}</style>\n" +
			"<table>\n  <thead>\n    <tr>")
		for _, column := range columns {
			output.WriteString("<th scope=\"col\">" + html.EscapeString(column) + "</th>")
		}
		output.WriteString("</tr>\n  </thead>\n  <tbody>\n")
		for _, row := range rows {
			output.WriteString("    <tr>")
			for _, cell := range row {
				output.WriteString("<td>" + html.EscapeString(displayCell(cell, "NULL")) + "</td>")
			}
			output.WriteString("</tr>\n")
		}
		output.WriteString("  </tbody>\n</table>\n")
	case "csv":
		line := func(cells []any) {
			for i, cell := range cells {
				if i > 0 {
					output.WriteByte(',')
				}
				output.WriteString("\"" + strings.ReplaceAll(displayCell(cell, ""), "\"", "\"\"") + "\"")
			}
			output.WriteString("\r\n")
		}
		header := make([]any, len(columns))
		for i, column := range columns {
			header[i] = column
		}
		line(header)
		for _, row := range rows {
			line(row)
		}
	case "text":
		output.WriteString(strings.Join(columns, "\t") + "\n")
		for _, row := range rows {
			cells := make([]string, len(row))
			for i, cell := range row {
				cells[i] = displayCell(cell, "NULL")
			}
			output.WriteString(strings.Join(cells, "\t") + "\n")
		}
	default:
		return "", errors.New("unknown database output format")
	}
	return output.String(), nil
}

func displayCell(value any, nullValue string) string {
	if value == nil {
		return nullValue
	}
	return fmt.Sprint(value)
}
