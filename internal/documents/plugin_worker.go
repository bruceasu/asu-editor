package documents

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"asu-editor/internal/database"
	"asu-editor/internal/plugins"
)

type markdownPluginInput struct {
	Text string `json:"text"`
	Name string `json:"name"`
}

type databasePluginInput struct {
	Connection database.Connection `json:"connection"`
	Statement  string              `json:"statement"`
	Affected   bool                `json:"affected"`
}

// ServePluginWorker is the native-tool adapter process. It only communicates
// with the editor through the same request and reply as an external plugin.
func ServePluginWorker(stdin io.Reader, stdout io.Writer) error {
	var req plugins.Request
	decoder := json.NewDecoder(io.LimitReader(stdin, plugins.RequestLimit+1))
	reply := plugins.Reply{Protocol: plugins.Protocol}
	if err := decoder.Decode(&req); err != nil || req.Protocol != plugins.Protocol {
		reply.Error = "invalid plugin request"
	} else {
		kind, value, err := runPluginAdapter(context.Background(), req)
		if err == nil {
			var data json.RawMessage
			data, err = json.Marshal(value)
			if err == nil {
				reply.Result = &plugins.Result{Type: kind, Data: data}
			}
		}
		if err != nil {
			reply.Error = err.Error()
		}
	}
	return json.NewEncoder(stdout).Encode(reply)
}

func runPluginAdapter(ctx context.Context, req plugins.Request) (string, any, error) {
	switch req.Plugin + "/" + req.Command {
	case "sort/sort", "diff/compare", "ctags/symbols":
		var input nativeToolRequest
		if err := json.Unmarshal(req.Input, &input); err != nil {
			return "", nil, err
		}
		input.Action = map[string]string{"sort": "sort", "diff": "diff", "ctags": "symbols"}[req.Plugin]
		if input.Action == "symbols" && input.Language != "" {
			input.Option = input.Language
		}
		value, err := runNativeTextTool(ctx, input)
		return map[string]string{"sort": "text", "diff": "diff", "ctags": "symbols"}[req.Plugin], value, err
	case "opencc/convert":
		var input nativeToolRequest
		if err := json.Unmarshal(req.Input, &input); err != nil {
			return "", nil, err
		}
		text, err := convertOpenCC(ctx, input.Text, input.Option)
		return "text", map[string]string{"text": text}, err
	case "git/head":
		if !filepath.IsAbs(req.Context.Source) {
			return "", nil, errors.New("open a local file before comparing with Git HEAD")
		}
		doc, err := gitHeadDocument(ctx, req.Context.Source)
		return "document", doc, err
	case "md2html/html", "md2html/pdf", "md2html/docx":
		file, err := exportPluginFile(ctx, req)
		return "file", file, err
	case "psql/query", "mysql/query", "sqlite3/query", "redis-cli/query", "mongosh/query":
		var input databasePluginInput
		if err := json.Unmarshal(req.Input, &input); err != nil {
			return "", nil, err
		}
		kind := map[string]string{"psql": "postgres", "mysql": "mysql", "sqlite3": "sqlite", "redis-cli": "redis", "mongosh": "mongo"}[req.Plugin]
		input.Connection.Kind = kind
		config, err := readDatabaseSettings(req.Context.Config)
		if err != nil {
			return "", nil, err
		}
		runner := database.Runner{Clients: config.Clients, Configure: configureToolProcess}
		result, err := runner.Run(ctx, input.Connection, input.Statement, input.Affected)
		return "table", result, err
	default:
		if req.Command == "legacy-text" {
			var input textPluginRequest
			if err := json.Unmarshal(req.Input, &input); err != nil {
				return "", nil, err
			}
			input.ID = req.Plugin
			result, err := runTextPlugin(ctx, input)
			return "text", result, err
		}
		return "", nil, errors.New("unknown bundled plugin command")
	}
}

func exportPluginFile(ctx context.Context, req plugins.Request) (plugins.FileResult, error) {
	var input markdownPluginInput
	if err := json.Unmarshal(req.Input, &input); err != nil {
		return plugins.FileResult{}, err
	}
	if len(input.Text) > maxDocumentBytes || !filepath.IsAbs(req.Context.Workspace) {
		return plugins.FileResult{}, errors.New("invalid Markdown export input")
	}
	dir := req.Context.Workspace
	imageRoot := dir
	if req.Context.Source != "" {
		imageRoot = filepath.Dir(req.Context.Source)
	}
	name := strings.TrimSuffix(input.Name, filepath.Ext(input.Name)) + ".md"
	if !validFileName(name) || name == ".md" {
		name = "document.md"
	}
	source := filepath.Join(dir, name)
	if err := os.WriteFile(source, []byte(input.Text), 0600); err != nil {
		return plugins.FileResult{}, err
	}
	path, err := renderMarkdownExport(ctx, dir, source, imageRoot, req.Command)
	if err != nil {
		return plugins.FileResult{}, err
	}
	mime := map[string]string{
		"html": "text/html; charset=utf-8",
		"pdf":  "application/octet-stream",
		"docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	}[req.Command]
	return plugins.FileResult{Path: filepath.Base(path), Name: strings.TrimSuffix(name, ".md") + "." + req.Command, MIME: mime}, nil
}
