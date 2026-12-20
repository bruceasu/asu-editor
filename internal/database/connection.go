package database

import (
	"errors"
	"net/url"
	"path/filepath"
	"runtime"
	"strings"
)

func kindFromAddress(address string) string {
	scheme, _, _ := strings.Cut(address, "://")
	switch strings.ToLower(scheme) {
	case "postgresql", "postgres":
		return "postgres"
	case "mysql":
		return "mysql"
	case "sqlite":
		return "sqlite"
	case "redis", "rediss":
		return "redis"
	case "mongodb", "mongodb+srv":
		return "mongo"
	default:
		return ""
	}
}

func mongoDatabaseFromAddress(address string) string {
	_, authority, ok := strings.Cut(address, "://")
	if !ok {
		return ""
	}
	authority, _, _ = strings.Cut(authority, "?")
	_, path, ok := strings.Cut(authority, "/")
	if !ok || strings.Contains(path, "/") {
		return ""
	}
	name, _ := url.PathUnescape(path)
	return name
}

func sqlitePath(address string) (string, error) {
	if strings.HasPrefix(strings.ToLower(address), "sqlite://") {
		u, err := url.Parse(address)
		if err != nil || u.Host != "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return "", errors.New("invalid SQLite URL; use sqlite:/// followed by an absolute file path")
		}
		address = u.Path
		if runtime.GOOS == "windows" && len(address) > 2 && address[0] == '/' && address[2] == ':' {
			address = address[1:]
		}
	}
	path := filepath.FromSlash(address)
	if !filepath.IsAbs(path) {
		return "", errors.New("SQLite requires an absolute path to a database file")
	}
	return filepath.Clean(path), nil
}
