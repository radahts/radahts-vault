package secret

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/raucheacho/radahts-vault/internal/config"
	"github.com/raucheacho/radahts-vault/internal/prompt"
)

// Android gère les keystores Android.
type Android struct {
	ProjectRoot string
	Cfg         *config.Config
}

// Name retourne l'identifiant du type de secret.
func (a *Android) Name() string {
	return "android"
}

// Collect détecte le keystore, extrait les métadonnées et retourne un Secret.
func (a *Android) Collect() (Secret, error) {
	keystores, err := findKeystores(a.ProjectRoot)
	if err != nil {
		return Secret{}, err
	}

	var keystorePath string
	if len(keystores) == 0 {
		fmt.Println("No keystore found in android/app/.")
		fmt.Println("You can create one with the following command:")
		fmt.Printf("  keytool -genkeypair -v -keystore android/app/upload-keystore.jks -alias upload -keyalg RSA -keysize 2048 -validity 10000\n")
		return Secret{}, fmt.Errorf("no keystore found")
	}

	if len(keystores) == 1 {
		keystorePath = keystores[0]
		fmt.Printf("Found keystore: %s\n", keystorePath)
	} else {
		fmt.Println("Multiple keystores found:")
		for i, k := range keystores {
			fmt.Printf("  %d) %s\n", i+1, k)
		}
		choice := prompt.Int("Select keystore: ", 1, len(keystores))
		keystorePath = keystores[choice-1]
	}

	alias := prompt.String("Keystore alias [upload]: ", "upload")
	storePass := prompt.Password("Keystore password: ")

	sha1, sha256, err := extractFingerprints(keystorePath, alias, storePass)
	if err != nil {
		return Secret{}, fmt.Errorf("failed to extract fingerprints: %w", err)
	}

	data, err := os.ReadFile(keystorePath)
	if err != nil {
		return Secret{}, fmt.Errorf("failed to read keystore: %w", err)
	}

	now := time.Now()
	return Secret{
		ID:        fmt.Sprintf("%s-android-%d", a.Cfg.Project.Package, now.Unix()),
		Type:      "android",
		Project:   a.Cfg.Project.Package,
		CreatedAt: now,
		UpdatedAt: now,
		Payload: map[string][]byte{
			"keystore": data,
		},
		Meta: map[string]string{
			"sha1":    sha1,
			"sha256":  sha256,
			"alias":   alias,
			"path":    keystorePath,
			"package": a.Cfg.Project.Package,
		},
	}, nil
}

// Restore écrit le keystore et met à jour la config gradle.
func (a *Android) Restore(s Secret) error {
	data, ok := s.Payload["keystore"]
	if !ok {
		return fmt.Errorf("keystore payload missing")
	}

	// Déterminer le chemin cible
	relPath := s.Meta["path"]
	if relPath == "" {
		relPath = "android/app/upload-keystore.jks"
	}
	targetPath := filepath.Join(a.ProjectRoot, relPath)

	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(targetPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write keystore: %w", err)
	}

	fmt.Printf("Keystore restored to %s\n", targetPath)

	// Mettre à jour gradle.properties
	alias := s.Meta["alias"]
	if alias == "" {
		alias = "upload"
	}
	if err := updateGradleProperties(a.ProjectRoot, relPath, alias); err != nil {
		fmt.Printf("Warning: could not update gradle.properties: %v\n", err)
	}

	return nil
}

// Validate vérifie l'état du signing Android.
func (a *Android) Validate() error {
	cfg := a.Cfg
	if cfg.Android.KeystorePath == "" {
		return fmt.Errorf("android.keystore_path not configured")
	}
	path := filepath.Join(a.ProjectRoot, cfg.Android.KeystorePath)
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("keystore not found at %s", path)
	}

	gradlePath := filepath.Join(a.ProjectRoot, "android", "gradle.properties")
	if _, err := os.Stat(gradlePath); err == nil {
		data, err := os.ReadFile(gradlePath)
		if err != nil {
			return fmt.Errorf("failed to read gradle.properties: %w", err)
		}
		content := string(data)
		missing := []string{}
		if !strings.Contains(content, "MYAPP_UPLOAD_STORE_FILE=") {
			missing = append(missing, "MYAPP_UPLOAD_STORE_FILE")
		}
		if !strings.Contains(content, "MYAPP_UPLOAD_KEY_ALIAS=") {
			missing = append(missing, "MYAPP_UPLOAD_KEY_ALIAS")
		}
		if len(missing) > 0 {
			return fmt.Errorf("missing signing config in gradle.properties: %v", missing)
		}
	}
	return nil
}

func findKeystores(root string) ([]string, error) {
	patterns := []string{
		"android/app/*.jks",
		"android/app/*.keystore",
	}
	var results []string
	for _, p := range patterns {
		matches, err := filepath.Glob(filepath.Join(root, p))
		if err != nil {
			return nil, err
		}
		for _, m := range matches {
			results = append(results, m)
		}
	}
	return results, nil
}

func extractFingerprints(keystorePath, alias, password string) (sha1, sha256 string, err error) {
	keytool := findKeytool()
	cmd := exec.Command(keytool, "-list", "-v", "-keystore", keystorePath, "-alias", alias, "-storepass", password)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", "", fmt.Errorf("keytool failed: %w\n%s", err, string(out))
	}

	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "SHA1:") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				sha1 = strings.TrimSpace(parts[1])
			}
		}
		if strings.Contains(line, "SHA256:") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				sha256 = strings.TrimSpace(parts[1])
			}
		}
	}
	return sha1, sha256, nil
}

func findKeytool() string {
	if jh := os.Getenv("JAVA_HOME"); jh != "" {
		p := filepath.Join(jh, "bin", "keytool")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return "keytool"
}

func updateGradleProperties(root, keystorePath, alias string) error {
	gradlePath := filepath.Join(root, "android", "gradle.properties")
	if _, err := os.Stat(gradlePath); err != nil {
		// Pas de gradle.properties, on ne fait rien
		return nil
	}

	data, err := os.ReadFile(gradlePath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	newLines := []string{}
	updated := map[string]bool{
		"MYAPP_UPLOAD_STORE_FILE": false,
		"MYAPP_UPLOAD_KEY_ALIAS":  false,
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		for key := range updated {
			if strings.HasPrefix(trimmed, key+"=") {
				updated[key] = true
				if key == "MYAPP_UPLOAD_STORE_FILE" {
					line = fmt.Sprintf("MYAPP_UPLOAD_STORE_FILE=%s", filepath.Base(keystorePath))
				} else if key == "MYAPP_UPLOAD_KEY_ALIAS" {
					line = fmt.Sprintf("MYAPP_UPLOAD_KEY_ALIAS=%s", alias)
				}
			}
		}
		newLines = append(newLines, line)
	}

	for key, done := range updated {
		if !done {
			if key == "MYAPP_UPLOAD_STORE_FILE" {
				newLines = append(newLines, fmt.Sprintf("MYAPP_UPLOAD_STORE_FILE=%s", filepath.Base(keystorePath)))
			} else if key == "MYAPP_UPLOAD_KEY_ALIAS" {
				newLines = append(newLines, fmt.Sprintf("MYAPP_UPLOAD_KEY_ALIAS=%s", alias))
			}
		}
	}

	return os.WriteFile(gradlePath, []byte(strings.Join(newLines, "\n")), 0644)
}

// Prompt helpers

