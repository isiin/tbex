package cli

import (
	"errors"
	"fmt"

	"github.com/isiin/tbex/internal/container"
	"github.com/isiin/tbex/internal/env"
	"github.com/isiin/tbex/internal/exporter/exportapp"
	"github.com/isiin/tbex/internal/exporter/exportbin"
	"github.com/isiin/tbex/internal/manifest"

	"github.com/spf13/cobra"
)

func NewExportCmd(cfg *env.EnvConfig, m *manifest.Manifest) *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "export",
		Aliases: []string{"ex"},
		Short:   "Export commands",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}
	cmd.AddCommand(
		NewExportAppCmd(cfg, m),
		NewExportBinCmd(cfg, m),
	)
	return cmd
}

func NewExportAppCmd(cfg *env.EnvConfig, m *manifest.Manifest) *cobra.Command {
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

func NewExportBinCmd(cfg *env.EnvConfig, m *manifest.Manifest) *cobra.Command {
	var exportPath string
	var extraFlags string
	var sudo bool
	var cmd = &cobra.Command{
		Use:     "bin BIN_PATH",
		Aliases: []string{"b"},
		Short:   "Creates a wrapper script for a command inside a Toolbx container under the host's $HOME/.local/bin.",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				cmd.Help()
				cmd.Println()
				return fmt.Errorf("BIN_PATH is required")
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if !cfg.IsInsideContainer {
				return errors.New("this command be run inside a container")
			}
			if !container.HasBin(args[0]) {
				return fmt.Errorf("%s is not installed in the container", args[0])
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			toolboxPath, err := container.GetHostToolboxPath(cmd.Context())
			if err != nil {
				return err
			}
			return exportbin.Run(cmd.Context(), m,
				exportbin.Param{
					ContID:      cfg.ContID,
					BinPath:     args[0],
					ExportDir:   exportPath,
					ExtraFlags:  extraFlags,
					Sudo:        sudo,
					ToolboxPath: toolboxPath,
				})
		},
	}
	cmd.Flags().StringVar(
		&exportPath,
		"export-path",
		"",
		"path where to export the binary")
	cmd.Flags().StringVar(
		&extraFlags,
		"extra-flags",
		"",
		"extra flags to add to the Exec command")
	cmd.Flags().BoolVar(
		&sudo,
		"sudo",
		false,
		"specify if the exported command should be run as sudo")
	return cmd
}
