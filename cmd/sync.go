package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/raucheacho/radahts-vault/internal/config"
	"github.com/raucheacho/radahts-vault/internal/crypto"
	"github.com/raucheacho/radahts-vault/internal/prompt"
	"github.com/raucheacho/radahts-vault/internal/secret"
	"github.com/raucheacho/radahts-vault/internal/storage"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Restaure le backup depuis Google Drive",
	RunE: func(cmd *cobra.Command, args []string) error {
		root, cfg, err := resolveProjectRoot()
		if err != nil {
			return err
		}

		gdrive, err := storage.NewGDrive(context.Background())
		if err != nil {
			return err
		}

		var filename string
		if cfg.Android.BackupID != "" {
			filename = cfg.Android.BackupID
		} else {
			files, err := gdrive.List()
			if err != nil {
				return err
			}
			var candidates []storage.FileInfo
			prefix := cfg.Project.Package + "-android-"
			for _, f := range files {
				if strings.HasPrefix(f.Name, prefix) && strings.HasSuffix(f.Name, ".enc") {
					candidates = append(candidates, f)
				}
			}
			if len(candidates) == 0 {
				return fmt.Errorf("no backup found for project %s", cfg.Project.Package)
			}
			sort.Slice(candidates, func(i, j int) bool {
				return candidates[i].Name > candidates[j].Name
			})
			filename = candidates[0].Name
			fmt.Printf("Using latest backup: %s\n", filename)
		}

		encrypted, err := gdrive.Download(filename)
		if err != nil {
			return err
		}

		passphrase := prompt.Password("Enter recovery passphrase: ")
		data, err := crypto.Decrypt(encrypted, passphrase)
		if err != nil {
			return err
		}

		var s secret.Secret
		if err := json.Unmarshal(data, &s); err != nil {
			return fmt.Errorf("failed to unmarshal secret: %w", err)
		}

		android := &secret.Android{
			ProjectRoot: root,
			Cfg:         cfg,
		}
		if err := android.Restore(s); err != nil {
			return err
		}

		// Mettre à jour la config si le backup_id a changé
		if cfg.Android.BackupID != filename {
			cfg.Android.BackupID = filename
			cfgPath := filepath.Join(root, config.DefaultFilename)
			_ = cfg.Save(cfgPath)
		}

		fmt.Println("Sync completed successfully.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
