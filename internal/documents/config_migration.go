package documents

import (
	"bytes"
	"errors"
	"os"
	"reflect"

	"github.com/pelletier/go-toml/v2"
)

const legacyConfigMarker = "# ASU Editor imported settings from asu-edit/config.toml.\n"

func (api *fileAPI) migrateUserConfig(legacyPath string) error {
	if _, err := os.Stat(legacyPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	lock, err := api.lockWorkspaces()
	if err != nil {
		return err
	}
	defer lock.Close()
	legacy, err := os.ReadFile(legacyPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	current, err := os.ReadFile(api.userConfigPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if bytes.HasPrefix(current, []byte(legacyConfigMarker)) {
		return archiveLegacyConfig(legacyPath)
	}
	var legacySettings map[string]any
	settings := make(map[string]any)
	if err := toml.Unmarshal(legacy, &legacySettings); err != nil {
		return errors.New("legacy config.toml is invalid")
	}
	if err := toml.Unmarshal(current, &settings); err != nil {
		return errors.New("current config.toml is invalid")
	}
	mergeMissingConfig(settings, legacySettings)

	// Appending retains comments and formatting in the usual case of disjoint tables.
	bom := []byte{0xef, 0xbb, 0xbf}
	merged := bytes.Join([][]byte{bytes.TrimPrefix(current, bom), bytes.TrimPrefix(legacy, bom)}, []byte("\n\n"))
	var combined map[string]any
	if toml.Unmarshal(merged, &combined) != nil || !reflect.DeepEqual(combined, settings) {
		merged, err = toml.Marshal(settings)
		if err != nil {
			return err
		}
		if err := backupConfig(api.userConfigPath+".pre-migration", current); err != nil {
			return err
		}
	}
	if err := writeConfigFile(api.userConfigPath, append([]byte(legacyConfigMarker), merged...)); err != nil {
		return err
	}
	return archiveLegacyConfig(legacyPath)
}

func mergeMissingConfig(current, legacy map[string]any) {
	for key, value := range legacy {
		existing, found := current[key]
		if !found {
			current[key] = value
			continue
		}
		currentTable, currentIsTable := existing.(map[string]any)
		legacyTable, legacyIsTable := value.(map[string]any)
		if currentIsTable && legacyIsTable {
			mergeMissingConfig(currentTable, legacyTable)
		}
	}
}

func backupConfig(path string, data []byte) error {
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return writeConfigFile(path, data)
}

func archiveLegacyConfig(path string) error {
	if _, err := os.Stat(path + ".migrated"); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.Rename(path, path+".migrated")
}
