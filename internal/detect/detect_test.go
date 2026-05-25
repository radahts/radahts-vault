package detect

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectExpo(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "app.json"), []byte(`{"expo":{"android":{"package":"com.expo.app"}}}`), 0644)

	info, err := Detect(dir)
	if err != nil {
		t.Fatalf("detect failed: %v", err)
	}
	if info.Type != "expo" {
		t.Fatalf("expected expo, got %s", info.Type)
	}
	if info.PackageName != "com.expo.app" {
		t.Fatalf("expected com.expo.app, got %s", info.PackageName)
	}
}

func TestDetectFlutter(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "pubspec.yaml"), []byte("name: flutter_app\n"), 0644)
	os.MkdirAll(filepath.Join(dir, "android", "app", "src", "main"), 0755)
	os.WriteFile(filepath.Join(dir, "android", "app", "src", "main", "AndroidManifest.xml"), []byte(`<manifest package="com.flutter.app">`), 0644)

	info, err := Detect(dir)
	if err != nil {
		t.Fatalf("detect failed: %v", err)
	}
	if info.Type != "flutter" {
		t.Fatalf("expected flutter, got %s", info.Type)
	}
	if info.PackageName != "com.flutter.app" {
		t.Fatalf("expected com.flutter.app, got %s", info.PackageName)
	}
}

func TestDetectReactNative(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "package.json"), []byte(`{"name":"rn-app"}`), 0644)
	os.MkdirAll(filepath.Join(dir, "android", "app", "src", "main"), 0755)
	os.WriteFile(filepath.Join(dir, "android", "app", "src", "main", "AndroidManifest.xml"), []byte(`<manifest package="com.rn.app">`), 0644)

	info, err := Detect(dir)
	if err != nil {
		t.Fatalf("detect failed: %v", err)
	}
	if info.Type != "react-native" {
		t.Fatalf("expected react-native, got %s", info.Type)
	}
}

func TestDetectUnknown(t *testing.T) {
	dir := t.TempDir()
	_, err := Detect(dir)
	if err == nil {
		t.Fatal("expected error for unknown project")
	}
}
