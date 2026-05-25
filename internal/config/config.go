package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

const DefaultFilename = ".radahts-vault.toml"

// Config représente la configuration locale d'un projet.
type Config struct {
	Project  ProjectConfig  `toml:"project"`
	Android  AndroidConfig  `toml:"android,omitempty"`
	Storage  StorageConfig  `toml:"storage"`
}

type ProjectConfig struct {
	Name    string `toml:"name"`
	Package string `toml:"package"`
	Type    string `toml:"type"` // expo, react-native, flutter, android
}

type AndroidConfig struct {
	KeystorePath string `toml:"keystore_path,omitempty"`
	Alias        string `toml:"alias,omitempty"`
	BackupID     string `toml:"backup_id,omitempty"`
}

type StorageConfig struct {
	Backend string `toml:"backend"`
}

// Load lit le fichier TOML depuis le chemin donné.
func Load(path string) (*Config, error) {
	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	return &cfg, nil
}

// Save écrit la configuration dans le fichier TOML.
func (c *Config) Save(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}
	defer f.Close()

	enc := toml.NewEncoder(f)
	if err := enc.Encode(c); err != nil {
		return fmt.Errorf("failed to encode config: %w", err)
	}
	return nil
}

// FindProjectRoot remonte l'arborescence depuis cwd pour trouver un fichier config.
func FindProjectRoot(cwd string) (root string, cfg *Config, err error) {
	dir := cwd
	for {
		path := filepath.Join(dir, DefaultFilename)
		if _, err := os.Stat(path); err == nil {
			cfg, err := Load(path)
			if err != nil {
				return "", nil, err
			}
			return dir, cfg, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", nil, fmt.Errorf("no %s found in current directory or parents", DefaultFilename)
}
