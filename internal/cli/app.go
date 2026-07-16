package cli

import (
	"errors"
	"fmt"

	"github.com/isiin/tbex/internal/container"
	"github.com/isiin/tbex/internal/env"
	"github.com/isiin/tbex/internal/exporter/exportapp"
	"github.com/isiin/tbex/internal/manifest"

	"github.com/spf13/cobra"
)

func NewAppCmd(cfg *env.EnvConfig, m *manifest.Manifest) *cobra.Command {
	var exclude []string
	var extraFlags string
	var exportLabel string
	var cmd = &cobra.Command{
		Use:     "app BIN_NAME",
		Aliases: []string{"a"},
		Short:   "Exports desktop and icon files of a GUI application from within a Toolbx container to the host.",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				cmd.Help()
				cmd.Println()
				return fmt.Errorf("BIN_NAME is required")
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if !cfg.IsInsideContainer {
				return errors.New("this command be run inside a container")
			}
			if !container.HasApp(args[0]) {
				return fmt.Errorf("%s is not installed in the container", args[0])
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			toolboxPath, err := container.GetHostToolboxPath(cmd.Context())
			if err != nil {
				return err
			}
			return exportapp.Run(cmd.Context(), m,
				exportapp.Param{
					ContID:      cfg.ContID,
					BinName:     args[0],
					Excludes:    exclude,
					ExtraFlags:  extraFlags,
					ExportLabel: exportLabel,
					ToolboxPath: toolboxPath,
				})
		},
	}

	cmd.Flags().StringArrayVarP(
		&exclude,
		"exclude",
		"e",
		[]string{},
		"exclude desktop file name.\ne.g. tbex export app brave-browser --exclude com.brave")
	cmd.Flags().StringVar(
		&extraFlags,
		"extra-flags",
		"",
		"extra flags to add to the Exec command")
	cmd.Flags().StringVar(
		&exportLabel,
		"export-label",
		"",
		"label to add to exported application name.\nUse \"none\" to disable.\nDefaults to (on $container_name)")
	return cmd
}
