package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/raucheacho/radahts-vault/internal/config"
	"github.com/spf13/cobra"
)

var (
	cfgFile string
	project string
	version string
	commit  string
	date    string

	rootCmd = &cobra.Command{
		Use:   "vradahts",
		Short: "Gestion chiffrée de secrets mobiles",
		Long: `radahts-vault est un outil CLI qui permet de sauvegarder, synchroniser
et restaurer des secrets de développement mobile (keystores, clés SSH, certificats)
entre machines, sans jamais dépendre d'un serveur tiers.`,
	}
)

func SetVersion(v, c, d string) {
	version = v
	commit = c
	date = d
	rootCmd.Version = fmt.Sprintf("%s (commit %s, built %s)", version, commit, date)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "chemin vers le fichier de config (.radahts-vault.toml)")
	rootCmd.PersistentFlags().StringVarP(&project, "project", "p", "", "répertoire racine du projet")
}

// resolveProjectRoot détermine le répertoire projet et la config associée.
func resolveProjectRoot() (string, *config.Config, error) {
	if project != "" {
		abs, err := filepath.Abs(project)
		if err != nil {
			return "", nil, err
		}
		cfgPath := filepath.Join(abs, config.DefaultFilename)
		if cfgFile != "" {
			cfgPath = cfgFile
		}
		cfg, err := config.Load(cfgPath)
		if err != nil {
			return "", nil, err
		}
		return abs, cfg, nil
	}

	cwd, err := os.Getwd()
	if err != nil {
		return "", nil, err
	}

	if cfgFile != "" {
		cfg, err := config.Load(cfgFile)
		if err != nil {
			return "", nil, err
		}
		return filepath.Dir(cfgFile), cfg, nil
	}

	return config.FindProjectRoot(cwd)
}
