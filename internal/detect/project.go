package detect

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ProjectInfo contient les métadonnées du projet détecté.
type ProjectInfo struct {
	Type        string
	PackageName string
	RootDir     string
	AndroidDir  string
}

// Detect analyse le répertoire courant et identifie le type de projet mobile.
func Detect(root string) (*ProjectInfo, error) {
	// Expo
	expoFiles := []string{"app.json", "app.config.js", "app.config.ts"}
	for _, f := range expoFiles {
		path := filepath.Join(root, f)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			pkg, err := parseExpoPackage(path)
			if err != nil {
				pkg = ""
			}
			return &ProjectInfo{
				Type:        "expo",
				PackageName: pkg,
				RootDir:     root,
				AndroidDir:  filepath.Join(root, "android"),
			}, nil
		}
	}

	// Flutter
	flutterPubspec := filepath.Join(root, "pubspec.yaml")
	if info, err := os.Stat(flutterPubspec); err == nil && !info.IsDir() {
		androidDir := filepath.Join(root, "android")
		if _, err := os.Stat(androidDir); err == nil {
			pkg, err := parseAndroidPackage(androidDir)
			if err != nil {
				pkg = ""
			}
			return &ProjectInfo{
				Type:        "flutter",
				PackageName: pkg,
				RootDir:     root,
				AndroidDir:  androidDir,
			}, nil
		}
	}

	// React Native
	pkgJSON := filepath.Join(root, "package.json")
	if info, err := os.Stat(pkgJSON); err == nil && !info.IsDir() {
		// Vérifier qu'il n'y a pas Expo (déjà testé)
		androidDir := filepath.Join(root, "android")
		if _, err := os.Stat(androidDir); err == nil {
			pkg, err := parseAndroidPackage(androidDir)
			if err != nil {
				pkg = ""
			}
			return &ProjectInfo{
				Type:        "react-native",
				PackageName: pkg,
				RootDir:     root,
				AndroidDir:  androidDir,
			}, nil
		}
	}

	// Android natif
	buildGradle := filepath.Join(root, "build.gradle")
	manifest := filepath.Join(root, "AndroidManifest.xml")
	if _, err1 := os.Stat(buildGradle); err1 == nil {
		if _, err2 := os.Stat(manifest); err2 == nil {
			pkg, err := parseAndroidPackage(root)
			if err != nil {
				pkg = ""
			}
			return &ProjectInfo{
				Type:        "android",
				PackageName: pkg,
				RootDir:     root,
				AndroidDir:  root,
			}, nil
		}
	}

	return nil, fmt.Errorf("could not detect project type in %s", root)
}

func parseExpoPackage(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var expo struct {
		Expo struct {
			Android struct {
				Package string `json:"package"`
			} `json:"android"`
		} `json:"expo"`
	}
	if err := json.Unmarshal(data, &expo); err == nil && expo.Expo.Android.Package != "" {
		return expo.Expo.Android.Package, nil
	}
	// Fallback: chercher "package" n'importe où dans le JSON brut
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return "", err
	}
	if expoRaw, ok := raw["expo"]; ok {
		var expoMap map[string]json.RawMessage
		if err := json.Unmarshal(expoRaw, &expoMap); err == nil {
			if androidRaw, ok := expoMap["android"]; ok {
				var androidMap map[string]json.RawMessage
				if err := json.Unmarshal(androidRaw, &androidMap); err == nil {
					if pkgRaw, ok := androidMap["package"]; ok {
						var pkg string
						if err := json.Unmarshal(pkgRaw, &pkg); err == nil {
							return pkg, nil
						}
					}
				}
			}
		}
	}
	return "", fmt.Errorf("package not found in expo config")
}

func parseAndroidPackage(androidDir string) (string, error) {
	manifest := filepath.Join(androidDir, "app", "src", "main", "AndroidManifest.xml")
	if _, err := os.Stat(manifest); err != nil {
		manifest = filepath.Join(androidDir, "src", "main", "AndroidManifest.xml")
	}
	data, err := os.ReadFile(manifest)
	if err != nil {
		return "", err
	}
	// Extraction naive du package
	content := string(data)
	idx := strings.Index(content, "package=\"")
	if idx == -1 {
		return "", fmt.Errorf("package attribute not found in manifest")
	}
	start := idx + len("package=\"")
	end := strings.Index(content[start:], "\"")
	if end == -1 {
		return "", fmt.Errorf("malformed package attribute")
	}
	return content[start : start+end], nil
}
