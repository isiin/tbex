package cli

import (
	"errors"
	"os"

	"github.com/isiin/tbex/internal/env"
	"github.com/isiin/tbex/internal/manifest"

	"github.com/spf13/cobra"
)

func NewListCmd(cfg *env.EnvConfig, m *manifest.Manifest) *cobra.Command {
	var l bool
	var cmd = &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "Lists all items currently exported to the host from the current container.",
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if !cfg.IsInsideContainer {
				return errors.New("this command be run inside a container")
			}
			return nil
		},
		Run: func(cmd *cobra.Command, args []string) {
			m.Containers.List(cfg.ContID, os.Stdout, l)
		},
	}
	cmd.Flags().BoolVarP(
		&l,
		"long",
		"l",
		false,
		"use a long listing format")
	return cmd
}
