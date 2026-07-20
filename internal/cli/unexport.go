package cli

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/isiin/tbex/internal/env"
	"github.com/isiin/tbex/internal/exporter"
	"github.com/isiin/tbex/internal/manifest"

	"github.com/spf13/cobra"
)

func NewUnexportCmd(env *env.Env, m *manifest.Manifest) *cobra.Command {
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
		ValidArgsFunction: func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
			var completions []string
			if len(args) < 1 {
				items := m.Containers[env.ContID]
				completions = slices.Collect(maps.Keys(items))
			}
			return completions, cobra.ShellCompDirectiveNoFileComp
		},
		PreRunE: func(_ *cobra.Command, _ []string) error {
			if !env.IsInsideContainer {
				return errors.New("this command must be run inside a container")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]
			item, exists := m.Containers[env.ContID][key]
			if !exists {
				return fmt.Errorf("%q for %s not exported", key, env.ContID)
			}
			if err := exporter.Unexport(cmd.Context(), m,
				exporter.UnexportParam{
					ContID: env.ContID,
					Key:    key,
					Type:   item.Type,
				}); err != nil {
				return err
			}
			cmd.Printf("Successfully removed %s\n", key)
			return nil
		},
	}
	return cmd
}
