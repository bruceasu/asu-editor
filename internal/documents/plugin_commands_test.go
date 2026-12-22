package documents

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"asu-editor/internal/plugins"
)

func TestExternalPluginCommands(t *testing.T) {
	root := t.TempDir()
	t.Setenv("ASU_PLUGINS_DIR", root)
	t.Setenv("ASU_TEST_EXTERNAL_PLUGIN", "1")
	dir := filepath.Join(root, "test-tool")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	executable := "fixture"
	if runtime.GOOS == "windows" {
		executable += ".exe"
	}
	binary, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, executable), binary, 0700); err != nil {
		t.Fatal(err)
	}
	manifest := `{"schema":1,"id":"test-tool","protocol":"asu-plugin-v1","platforms":{"` + runtime.GOOS + "-" + runtime.GOARCH +
		`":{"executable":"` + executable + `"}},"commands":[
			{"id":"upper","label":"Upper","menu":"tools","workflow":"text","input":"text","result":"text"},
			{"id":"download","label":"Download","menu":"file","workflow":"export","input":"document","result":"file"},
			{"id":"query","label":"Query","menu":"palette","workflow":"database","input":"query","result":"table",
			 "driver":"fixture-db","schemes":["fixture"],"query":{"label":"Fixture","address":"fixture://localhost/db","extension":"txt","comment":"#","examples":{"Query":"read"}}}
		]}`
	if err := os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	command, err := commandRegistry.Command("test-tool", "upper")
	if err != nil || command.Menu != "tools" {
		t.Fatalf("command declaration was not discovered: %+v %v", command, err)
	}
	api := fileAPI{}
	run := func(command string) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(http.MethodPost, "/api/plugin-commands/run", strings.NewReader(
			`{"plugin":"test-tool","command":"`+command+`","input":{"text":"hello"}}`))
		response := httptest.NewRecorder()
		api.servePluginCommand(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", command, response.Code, response.Body)
		}
		return response
	}
	if reply := run("upper").Body.String(); !strings.Contains(reply, `"type":"text","data":{"text":"HELLO"}`) {
		t.Fatalf("unexpected reply: %s", reply)
	}
	if reply := run("download"); reply.Body.String() != "HELLO" || reply.Header().Get("X-ASU-Filename") != "example.txt" {
		t.Fatalf("unexpected file reply: %s, %v", reply.Body, reply.Header())
	}
	query := httptest.NewRecorder()
	api.serveDatabase(query, httptest.NewRequest(http.MethodPost, "/api/database",
		strings.NewReader(`{"action":"run-editor","source":"# @connect fixture://localhost/db\n# @output csv\nread"}`)))
	if query.Code != http.StatusOK || !strings.Contains(query.Body.String(), `hello`) {
		t.Fatalf("new database scheme was not routed through its manifest: %d %s", query.Code, query.Body)
	}
}

func runTestExternalPlugin() int {
	var req plugins.Request
	if json.NewDecoder(os.Stdin).Decode(&req) != nil || req.Protocol != plugins.Protocol || req.Context.Config != "" {
		return 1
	}
	var input struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(req.Input, &input) != nil {
		return 1
	}
	text := strings.ToUpper(input.Text)
	value := any(map[string]string{"text": text})
	kind := "text"
	if req.Command == "download" {
		if err := os.WriteFile(filepath.Join(req.Context.Workspace, "result.txt"), []byte(text), 0600); err != nil {
			return 1
		}
		kind, value = "file", plugins.FileResult{Path: "result.txt", Name: "example.txt", MIME: "text/plain"}
	}
	if req.Command == "query" {
		kind, value = "table", map[string]any{"columns": []string{"example"}, "rows": [][]string{{"hello"}}}
	}
	data, err := json.Marshal(value)
	if err != nil {
		return 1
	}
	if json.NewEncoder(os.Stdout).Encode(plugins.Reply{Protocol: plugins.Protocol, Result: &plugins.Result{Type: kind, Data: data}}) != nil {
		return 1
	}
	return 0
}
