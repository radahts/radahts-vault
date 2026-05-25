package cmd

import (
	"context"
	"fmt"

	"github.com/raucheacho/radahts-vault/internal/secret"
	"github.com/raucheacho/radahts-vault/internal/storage"
	"github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Vérifie l'état du vault et du projet",
	RunE: func(cmd *cobra.Command, args []string) error {
		root, cfg, err := resolveProjectRoot()
		if err != nil {
			return err
		}

		fmt.Println("Checking configuration...")
		if cfg.Project.Package == "" {
			fmt.Println("  ✗ Project package not set")
		} else {
			fmt.Printf("  ✓ Project package: %s\n", cfg.Project.Package)
		}

		fmt.Println("Checking Android signing...")
		android := &secret.Android{ProjectRoot: root, Cfg: cfg}
		if err := android.Validate(); err != nil {
			fmt.Printf("  ✗ %v\n", err)
		} else {
			fmt.Println("  ✓ Android signing config looks good")
		}

		fmt.Println("Checking Google Drive connection...")
		gdrive, err := storage.NewGDrive(context.Background())
		if err != nil {
			fmt.Printf("  ✗ %v\n", err)
		} else {
			files, err := gdrive.List()
			if err != nil {
				fmt.Printf("  ✗ Failed to list files: %v\n", err)
			} else {
				fmt.Printf("  ✓ Connected (%d files in AppData)\n", len(files))
			}
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}
