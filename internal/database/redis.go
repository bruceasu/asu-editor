package database

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var redisCommandName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]*$`)

func redisArguments(command string) ([]any, error) {
	command = strings.TrimSpace(command)
	if strings.HasPrefix(command, "[") {
		var values []string
		if err := json.Unmarshal([]byte(command), &values); err != nil || len(values) == 0 || values[0] == "" {
			return nil, errors.New("enter a Redis command or a JSON array of strings")
		}
		args := make([]any, len(values))
		for i, value := range values {
			args[i] = value
		}
		return args, nil
	}

	var args []any
	var word strings.Builder
	var quote rune
	var inWord, escaped bool
	for _, char := range command {
		switch {
		case escaped:
			switch char {
			case 'n':
				word.WriteByte('\n')
			case 'r':
				word.WriteByte('\r')
			case 't':
				word.WriteByte('\t')
			default:
				word.WriteRune(char)
			}
			escaped = false
		case char == '\\':
			escaped, inWord = true, true
		case quote != 0:
			if char == quote {
				quote = 0
			} else {
				word.WriteRune(char)
			}
		case char == '"' || char == '\'':
			quote, inWord = char, true
		case unicode.IsSpace(char):
			if inWord {
				args = append(args, word.String())
				word.Reset()
				inWord = false
			}
		default:
			word.WriteRune(char)
			inWord = true
		}
	}
	if quote != 0 || escaped {
		return nil, errors.New("unterminated Redis quote or escape")
	}
	if inWord {
		args = append(args, word.String())
	}
	if len(args) == 0 || args[0] == "" {
		return nil, errors.New("enter a Redis command")
	}
	return args, nil
}

func (r Runner) runRedis(ctx context.Context, address, command string) (Result, error) {
	args, err := redisArguments(command)
	if err != nil {
		return Result{}, err
	}
	if !strings.Contains(address, "://") {
		address = "redis://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" || (u.Scheme != "redis" && u.Scheme != "rediss") || u.RawQuery != "" || u.Fragment != "" {
		return Result{}, errors.New("invalid Redis address or URL")
	}
	port := u.Port()
	if port == "" {
		port = "6379"
	}
	options := []string{"-2", "--json", "-e", "-h", u.Hostname(), "-p", port}
	if u.Scheme == "rediss" {
		options = append(options, "--tls")
	}
	if database := strings.TrimPrefix(u.Path, "/"); database != "" {
		if _, err := strconv.ParseUint(database, 10, 31); err != nil {
			return Result{}, errors.New("invalid Redis database number")
		}
		options = append(options, "-n", database)
	}
	var env []string
	if u.User != nil {
		if username := u.User.Username(); username != "" {
			options = append(options, "--user", username)
		}
		if password, set := u.User.Password(); set {
			env = append(env, "REDISCLI_AUTH="+password)
		}
	}
	if !redisCommandName.MatchString(args[0].(string)) {
		return Result{}, errors.New("invalid Redis command name")
	}
	for _, arg := range args {
		options = append(options, arg.(string))
	}
	out, err := r.runClient(ctx, "redis", "", env, options)
	if err != nil {
		return Result{}, err
	}
	var value any
	if err := newJSONDecoder(out).Decode(&value); err != nil {
		return Result{}, errors.New("redis-cli did not return JSON; use a client with --json support")
	}
	result := rowResult{Result: Result{Columns: []string{"value"}}}
	items, list := value.([]any)
	if !list {
		items = []any{value}
	}
	if list && strings.EqualFold(args[0].(string), "HGETALL") && len(items)%2 == 0 {
		result.Columns = []string{"field", "value"}
		for i := 0; i < len(items); i += 2 {
			if !result.add([]any{cellValue(items[i]), cellValue(items[i+1])}) {
				break
			}
		}
	} else {
		for _, item := range items {
			if !result.add([]any{cellValue(item)}) {
				break
			}
		}
	}
	if !result.Truncated {
		if text, err := json.MarshalIndent(value, "", "  "); err == nil && len(text) <= maxResultBytes {
			result.Text = string(text)
		}
	}
	return result.Result, nil
}
