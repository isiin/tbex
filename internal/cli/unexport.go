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

func NewUnexportCmd(cfg *env.EnvConfig, m *manifest.Manifest) *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "unexport BIN_NAME|BIN_PATH",
		Aliases: []string{"rm"},
		Short:   "Remove an exported item from the current container",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				_ = cmd.Help()
				cmd.Println()
				return errors.New("BIN_NAME or BIN_PATH is required")
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			var completions []string
			if len(args) < 1 {
				items := m.Containers[cfg.ContID]
				completions = slices.Collect(maps.Keys(items))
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
			key := args[0]
			item, exists := m.Containers[cfg.ContID][key]
			if !exists {
				return fmt.Errorf("%q for %s not exported", key, cfg.ContID)
			}
			if err := unexport.Run(cmd.Context(), m,
				unexport.Param{
					ContID: cfg.ContID,
					Key:    key,
					Type:   item.Type,
				}); err != nil {
				return err
			}
			fmt.Printf("Successfully removed %s\n", key)
			return nil
		},
	}
	return cmd
}
