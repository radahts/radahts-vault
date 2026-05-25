package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, DefaultFilename)

	cfg := &Config{
		Project: ProjectConfig{
			Name:    "test-app",
			Package: "com.test.app",
			Type:    "expo",
		},
		Storage: StorageConfig{Backend: "gdrive"},
		Android: AndroidConfig{
			KeystorePath: "android/app/test.jks",
			Alias:        "upload",
			BackupID:     "com.test.app-android-1234567890.enc",
		},
	}

	if err := cfg.Save(path); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	if loaded.Project.Name != cfg.Project.Name {
		t.Fatalf("name mismatch: got %q", loaded.Project.Name)
	}
	if loaded.Android.Alias != cfg.Android.Alias {
		t.Fatalf("alias mismatch: got %q", loaded.Android.Alias)
	}
}

func TestFindProjectRoot(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "a", "b", "c")
	os.MkdirAll(sub, 0755)

	cfgPath := filepath.Join(dir, DefaultFilename)
	os.WriteFile(cfgPath, []byte("[project]\nname=\"app\"\n"), 0644)

	root, _, err := FindProjectRoot(sub)
	if err != nil {
		t.Fatalf("find root failed: %v", err)
	}
	if root != dir {
		t.Fatalf("expected root %q, got %q", dir, root)
	}
}
