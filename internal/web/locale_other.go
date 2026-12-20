//go:build !windows

package web

import "os"

func systemLanguage() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if language := os.Getenv(name); language != "" {
			return language
		}
	}
	return ""
}
