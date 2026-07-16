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
		Short:   "Export desktop and icon files for an app in the current container",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				cmd.Help()
				cmd.Println()
				return errors.New("BIN_NAME is required")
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
		"exclude specific desktop file name (e.g. tbex app brave-browser --exclude com.brave)")
	cmd.Flags().StringVar(
		&extraFlags,
		"extra-flags",
		"",
		"extra flags to append to the Exec line in the desktop file")
	cmd.Flags().StringVar(
		&exportLabel,
		"export-label",
		"",
		"label to append to the Name line; defaults to \" (on CONTAINER_NAME)\" if omitted; use \"none\" to disable")
	return cmd
}
