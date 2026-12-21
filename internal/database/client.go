package database

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"asu-editor/internal/plugins"
)

var clientPrograms = map[string]string{
	"postgres": "psql",
	"mysql":    "mysql",
	"sqlite":   "sqlite3",
	"redis":    "redis-cli",
	"mongo":    "mongosh",
}

func (r Runner) runClient(ctx context.Context, kind, input string, env, args []string) ([]byte, error) {
	program := clientPrograms[kind]
	settings := r.Clients[kind]
	var executable string
	if settings.Executable != "" {
		executable, _ = exec.LookPath(settings.Executable)
	}
	if executable == "" {
		target, err := plugins.Locate(program)
		switch {
		case err == nil:
			executable = target.Executable
		case errors.Is(err, plugins.ErrUnavailable):
			executable, err = exec.LookPath(program)
			if err != nil {
				return nil, fmt.Errorf("%s is unavailable; configure database.clients.%s.executable or install %s on PATH", program, kind, program)
			}
		default:
			return nil, err
		}
	}
	options := append(append([]string{}, settings.Args...), args...)
	if kind == "mysql" && len(args) > 0 {
		// MySQL requires --no-defaults to be its first argument.
		options = append(append([]string{args[0]}, settings.Args...), args[1:]...)
	}
	cmd := exec.CommandContext(ctx, executable, options...)
	cmd.Env = append(cmd.Environ(), env...)
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	if r.Configure != nil {
		r.Configure(cmd)
	}
	output := limitedOutput{limit: maxResultBytes + 1<<20}
	diagnostic := limitedOutput{limit: 8192}
	cmd.Stdout, cmd.Stderr = &output, &diagnostic
	err := cmd.Run()
	switch {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case output.truncated:
		return nil, errors.New("database client output is too large; add a result limit")
	case err != nil:
		message := strings.TrimSpace(diagnostic.buffer.String())
		if message == "" {
			message = strings.TrimSpace(output.buffer.String())
		}
		if len(message) > 4096 {
			message = strings.ToValidUTF8(message[:4096], "") + "…"
		}
		if message == "" {
			return nil, fmt.Errorf("%s: %w", program, err)
		}
		return nil, fmt.Errorf("%s: %s", program, message)
	default:
		return output.buffer.Bytes(), nil
	}
}

type limitedOutput struct {
	buffer    bytes.Buffer
	limit     int
	truncated bool
}

func (o *limitedOutput) Write(p []byte) (int, error) {
	space := o.limit - o.buffer.Len()
	if len(p) > space {
		o.truncated = true
		_, _ = o.buffer.Write(p[:space])
	} else {
		_, _ = o.buffer.Write(p)
	}
	return len(p), nil
}
