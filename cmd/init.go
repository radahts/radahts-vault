package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/raucheacho/radahts-vault/internal/config"
	"github.com/raucheacho/radahts-vault/internal/detect"
	"github.com/raucheacho/radahts-vault/internal/prompt"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialise le vault dans le projet courant",
	RunE: func(cmd *cobra.Command, args []string) error {
		root := "."
		if project != "" {
			root = project
		}
		absRoot, err := filepath.Abs(root)
		if err != nil {
			return err
		}

		cfgPath := filepath.Join(absRoot, config.DefaultFilename)
		if _, err := os.Stat(cfgPath); err == nil {
			return fmt.Errorf("config already exists at %s", cfgPath)
		}

		info, err := detect.Detect(absRoot)
		if err != nil {
			return fmt.Errorf("project detection failed: %w", err)
		}

		fmt.Printf("Detected project: %s (%s)\n", info.Type, info.PackageName)

		passphrase := prompt.Password("Enter recovery passphrase (min 8 chars): ")
		if len(passphrase) < 8 {
			return fmt.Errorf("passphrase too short")
		}
		confirm := prompt.Password("Confirm passphrase: ")
		if passphrase != confirm {
			return fmt.Errorf("passphrases do not match")
		}
		_ = passphrase // La passphrase n'est pas stockée en clair

		cfg := &config.Config{
			Project: config.ProjectConfig{
				Name:    filepath.Base(absRoot),
				Package: info.PackageName,
				Type:    info.Type,
			},
			Storage: config.StorageConfig{
				Backend: "gdrive",
			},
		}

		if err := cfg.Save(cfgPath); err != nil {
			return err
		}

		// Ajouter au .gitignore si présent
		gitignore := filepath.Join(absRoot, ".gitignore")
		if _, err := os.Stat(gitignore); err == nil {
			data, _ := os.ReadFile(gitignore)
			if !strings.Contains(string(data), config.DefaultFilename) {
				f, _ := os.OpenFile(gitignore, os.O_APPEND|os.O_WRONLY, 0644)
				fmt.Fprintf(f, "\n%s\n", config.DefaultFilename)
				f.Close()
			}
		}

		fmt.Printf("Vault initialized at %s\n", cfgPath)
		fmt.Println("Run 'radahts-vault auth google' to link your Google account.")
		return nil
	},
}


func init() {
	rootCmd.AddCommand(initCmd)
}
