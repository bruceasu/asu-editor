//go:build !windows && !linux

package documents

import (
	"context"
	"errors"
	"os"
)

func preserveFileAccess(string, string, os.FileInfo) error { return nil }

var errNativeUnavailable = errors.New("native file dialogs are unavailable on this system")

func nativeFileFeatures() (bool, bool) { return false, false }
func installedFontFamilies(context.Context) ([]string, error) {
	return nil, errors.New("system font discovery is unavailable on this platform")
}
func chooseOpenFiles() ([]string, error)                  { return nil, errNativeUnavailable }
func chooseFolder() (string, error)                       { return "", errNativeUnavailable }
func lockWorkspaceFile(*os.File) error                    { return nil }
func chooseSaveFile(string, string, bool) (string, error) { return "", errNativeUnavailable }
func confirmElevatedSave(string) error                    { return errNativeUnavailable }
func runElevatedHelper(string, string) error              { return errNativeUnavailable }
func renameDocument(string, string) error                 { return errNativeUnavailable }
