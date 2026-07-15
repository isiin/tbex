package cli

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"github.com/isiin/tbex/internal/env"
	"github.com/isiin/tbex/internal/exporter/unexport"
	"github.com/isiin/tbex/internal/manifest"

	"github.com/spf13/cobra"
)

func NewUnexportCmd(cfg *env.EnvConfig) *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "unexport BIN_NAME|BIN_PATH",
		Aliases: []string{"rm"},
		Short:   "Removes the files exported to the host.",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				cmd.Help()
				cmd.Println()
				return fmt.Errorf("BIN_NAME or BIN_PATH is required")
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			var completions []string
			if len(args) < 1 {
				if m, err := manifest.New(); err == nil {
					items := m.GetItems(cfg.ContID)
					completions = slices.Collect(maps.Keys(items))
				}
			}
			return completions, cobra.ShellCompDirectiveNoFileComp
		},
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if !cfg.IsInsideContainer {
				return errors.New("this command be run inside a container")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return unexport.Run(cmd.Context(),
				unexport.Param{
					ContID: cfg.ContID,
					Key:    args[0],
				})
		},
	}
	return cmd
}
