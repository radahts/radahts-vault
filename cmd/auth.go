package cmd

import (
	"context"

	"github.com/raucheacho/radahts-vault/internal/storage"
	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Gère l'authentification",
}

var authGoogleCmd = &cobra.Command{
	Use:   "google",
	Short: "Authentifie avec Google Drive",
	RunE: func(cmd *cobra.Command, args []string) error {
		return storage.AuthGoogle(context.Background())
	},
}

func init() {
	rootCmd.AddCommand(authCmd)
	authCmd.AddCommand(authGoogleCmd)
}
