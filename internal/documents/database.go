package documents

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"

	"asu-editor/internal/database"
	"asu-editor/internal/plugins"

	"github.com/pelletier/go-toml/v2"
)

type databaseProfile struct {
	database.Connection
	AddressEnv string `toml:"address_env"`
	Label      string `toml:"label"`
}

type databaseProfileInfo struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Label string `json:"label"`
}

type databaseSettings struct {
	Connections map[string]databaseProfile `toml:"connections"`
	Clients     map[string]database.Client `toml:"clients"`
}

type databaseRequest struct {
	database.Connection
	Action    string `json:"action"`
	Profile   string `json:"profile"`
	Statement string `json:"statement"`
	Affected  bool   `json:"affected"`
	Source    string `json:"source"`
	Grant     string `json:"grant"`
}

func readDatabaseSettings(path string) (databaseSettings, error) {
	if path == "" {
		return databaseSettings{}, nil
	}
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return databaseSettings{}, nil
	}
	if err != nil {
		return databaseSettings{}, err
	}
	defer file.Close()
	var config struct {
		Database databaseSettings `toml:"database"`
	}
	if err := toml.NewDecoder(io.LimitReader(file, 1<<20)).Decode(&config); err != nil {
		return databaseSettings{}, errors.New("could not read the database settings in config.toml")
	}
	return config.Database, nil
}

func (api *fileAPI) serveDatabase(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		config, err := readDatabaseSettings(api.userConfigPath)
		if err != nil {
			apiError(w, http.StatusUnprocessableEntity, err)
			return
		}
		list := make([]databaseProfileInfo, 0, len(config.Connections))
		for id, profile := range config.Connections {
			if _, available := queryPlugin(profile.Connection); !available {
				continue
			}
			label := profile.Label
			if label == "" {
				label = id
			}
			list = append(list, databaseProfileInfo{ID: id, Kind: profile.Kind, Label: label})
		}
		slices.SortFunc(list, func(a, b databaseProfileInfo) int { return strings.Compare(a.ID, b.ID) })
		jsonResponse(w, http.StatusOK, list)
	case http.MethodPost:
		api.executeDatabaseRequest(w, r)
	default:
		w.Header().Set("Allow", "GET, POST")
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (api *fileAPI) executeDatabaseRequest(w http.ResponseWriter, r *http.Request) {
	var input databaseRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	switch input.Action {
	case "choose-sqlite":
		api.lock.Lock()
		paths, err := chooseOpenFiles()
		api.lock.Unlock()
		switch {
		case errors.Is(err, errCancelled):
			w.WriteHeader(http.StatusNoContent)
		case err != nil:
			apiError(w, http.StatusUnprocessableEntity, err)
		case len(paths) != 1:
			apiError(w, http.StatusUnprocessableEntity, errors.New("choose one SQLite database file"))
		default:
			jsonResponse(w, http.StatusOK, map[string]string{"path": paths[0]})
		}
		return
	case "run-editor":
		api.executeDatabaseScript(w, r, input)
		return
	case "run":
	default:
		apiError(w, http.StatusBadRequest, errors.New("unknown database operation"))
		return
	}
	conn := input.Connection
	if input.Profile != "" {
		var err error
		conn, err = api.profileConnection(input.Profile)
		if err != nil {
			apiError(w, http.StatusUnprocessableEntity, err)
			return
		}
	}
	result, err := api.runDatabase(r.Context(), conn, input.Statement, input.Affected)
	if err != nil {
		databaseRunFailure(w, err)
		return
	}
	jsonResponse(w, http.StatusOK, result)
}

func databaseRunFailure(w http.ResponseWriter, err error) {
	status := http.StatusUnprocessableEntity
	if errors.Is(err, context.DeadlineExceeded) {
		status = http.StatusGatewayTimeout
	}
	message := err.Error()
	if len(message) > 4096 {
		message = strings.ToValidUTF8(message[:4096], "") + "…"
	}
	apiError(w, status, errors.New(message))
}

func (api *fileAPI) profileConnection(id string) (database.Connection, error) {
	config, err := readDatabaseSettings(api.userConfigPath)
	if err != nil {
		return database.Connection{}, err
	}
	profile, ok := config.Connections[id]
	if !ok {
		return database.Connection{}, errors.New("database connection profile is unavailable")
	}
	conn := profile.Connection
	if profile.AddressEnv != "" {
		conn.Address = os.Getenv(profile.AddressEnv)
		if conn.Address == "" {
			return database.Connection{}, errors.New("the connection profile's environment variable is empty")
		}
	}
	return conn, nil
}

func (api *fileAPI) runDatabase(ctx context.Context, conn database.Connection, statement string, affected bool) (database.Result, error) {
	var result database.Result
	command, ok := queryPlugin(conn)
	if !ok {
		return result, errors.New("no plugin registered for this database type")
	}
	conn.Kind = command.Driver
	payload := databasePluginInput{Connection: conn, Statement: statement, Affected: affected}
	reply, cleanup, _, err := api.pluginCommand(ctx, command.Plugin, command.ID, payload, "")
	if err != nil {
		return result, err
	}
	defer cleanup()
	err = json.Unmarshal(reply.Data, &result)
	return result, err
}

func queryPlugin(conn database.Connection) (plugins.Command, bool) {
	scheme, _, hasScheme := strings.Cut(strings.TrimSpace(conn.Address), "://")
	for _, command := range commandRegistry.Commands() {
		if command.Workflow != "database" {
			continue
		}
		if conn.Kind != "" && command.Driver == conn.Kind ||
			conn.Kind == "" && hasScheme && slices.Contains(command.Schemes, strings.ToLower(scheme)) {
			return command, true
		}
	}
	return plugins.Command{}, false
}
