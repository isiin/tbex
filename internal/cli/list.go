package cli

import (
	"errors"
	"os"

	"github.com/isiin/tbex/internal/env"
	"github.com/isiin/tbex/internal/manifest"

	"github.com/spf13/cobra"
)

func NewListCmd(env *env.Env, m *manifest.Manifest) *cobra.Command {
	var l bool
	var cmd = &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List exported items from the current container",
		PreRunE: func(_ *cobra.Command, _ []string) error {
			if !env.IsInsideContainer {
				return errors.New("this command must be run inside a container")
			}
			return nil
		},
		Run: func(_ *cobra.Command, _ []string) {
			m.Containers.List(env.ContID, os.Stdout, l)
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
