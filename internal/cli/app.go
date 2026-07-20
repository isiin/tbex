package cli

import (
	"errors"
	"fmt"

	"github.com/isiin/tbex/internal/container"
	"github.com/isiin/tbex/internal/env"
	"github.com/isiin/tbex/internal/exporter"
	"github.com/isiin/tbex/internal/manifest"

	"github.com/spf13/cobra"
)

func NewAppCmd(env *env.Env, m *manifest.Manifest) *cobra.Command {
	var exclude []string
	var extraFlags string
	var exportLabel string
	var cmd = &cobra.Command{
		Use:     "app BIN_NAME",
		Aliases: []string{"a"},
		Short:   "Export desktop and icon files for an app in the current container",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				_ = cmd.Help()
				cmd.Println()
				return errors.New("BIN_NAME is required")
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		PreRunE: func(_ *cobra.Command, args []string) error {
			if !env.IsInsideContainer {
				return errors.New("this command must be run inside a container")
			}
			if !container.HasApp(args[0]) {
				return fmt.Errorf("%s is not installed in the container", args[0])
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			binName := args[0]
			if err := exporter.ExportApp(cmd.Context(), m,
				exporter.ExportAppParam{
					ContID:      env.ContID,
					BinName:     binName,
					Excludes:    exclude,
					ExtraFlags:  extraFlags,
					ExportLabel: exportLabel,
					ToolboxPath: env.HostToolboxPath,
				}); err != nil {
				return err
			}
			cmd.Printf("Successfully exported %s\n", binName)
			for _, d := range m.Containers[env.ContID][binName].Files {
				cmd.Printf("- %s\n", d)
			}
			return nil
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
