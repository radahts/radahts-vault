package cmd

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/raucheacho/radahts-vault/internal/storage"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Liste les backups disponibles dans Google Drive",
	RunE: func(cmd *cobra.Command, args []string) error {
		gdrive, err := storage.NewGDrive(context.Background())
		if err != nil {
			return err
		}

		files, err := gdrive.List()
		if err != nil {
			return err
		}

		if len(files) == 0 {
			fmt.Println("No backups found.")
			return nil
		}

		fmt.Printf("%-50s %10s %s\n", "NAME", "SIZE", "AGE")
		for _, f := range files {
			age := "unknown"
			parts := strings.Split(strings.TrimSuffix(f.Name, ".enc"), "-")
			if len(parts) >= 3 {
				ts := parts[len(parts)-1]
				if t, err := time.Parse("20060102", ts); err == nil {
					age = time.Since(t).Round(time.Hour * 24).String()
				} else if t, err := time.Parse("20060102150405", ts); err == nil {
					age = time.Since(t).Round(time.Hour * 24).String()
				} else {
					// Essayer unix timestamp
					if unix, err := strconv.ParseInt(ts, 10, 64); err == nil {
						age = time.Since(time.Unix(unix, 0)).Round(time.Hour * 24).String()
					}
				}
			}
			fmt.Printf("%-50s %10d %s\n", f.Name, f.Size, age)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
