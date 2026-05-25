package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"github.com/raucheacho/radahts-vault/internal/config"
	"github.com/raucheacho/radahts-vault/internal/crypto"
	"github.com/raucheacho/radahts-vault/internal/prompt"
	"github.com/raucheacho/radahts-vault/internal/secret"
	"github.com/raucheacho/radahts-vault/internal/storage"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Ajoute un secret au vault",
}

var addAndroidCmd = &cobra.Command{
	Use:   "android",
	Short: "Ajoute un keystore Android",
	RunE: func(cmd *cobra.Command, args []string) error {
		root, cfg, err := resolveProjectRoot()
		if err != nil {
			return err
		}

		android := &secret.Android{
			ProjectRoot: root,
			Cfg:         cfg,
		}

		s, err := android.Collect()
		if err != nil {
			return err
		}

		data, err := json.Marshal(s)
		if err != nil {
			return fmt.Errorf("failed to marshal secret: %w", err)
		}

		passphrase := prompt.Password("Enter recovery passphrase: ")
		encrypted, err := crypto.Encrypt(data, passphrase)
		if err != nil {
			return fmt.Errorf("encryption failed: %w", err)
		}

		gdrive, err := storage.NewGDrive(context.Background())
		if err != nil {
			return err
		}

		filename := fmt.Sprintf("%s-android-%d.enc", cfg.Project.Package, time.Now().Unix())
		if err := gdrive.Upload(filename, encrypted); err != nil {
			return err
		}

		// Mettre à jour la config locale
		cfg.Android.KeystorePath = s.Meta["path"]
		cfg.Android.Alias = s.Meta["alias"]
		cfg.Android.BackupID = filename
		cfgPath := filepath.Join(root, config.DefaultFilename)
		if err := cfg.Save(cfgPath); err != nil {
			return fmt.Errorf("failed to update config: %w", err)
		}

		fmt.Printf("Backup uploaded: %s\n", filename)
		fmt.Printf("SHA1: %s\n", s.Meta["sha1"])
		fmt.Printf("SHA256: %s\n", s.Meta["sha256"])
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.AddCommand(addAndroidCmd)
}
