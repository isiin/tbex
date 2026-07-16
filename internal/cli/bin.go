package cli

import (
	"errors"
	"fmt"

	"github.com/isiin/tbex/internal/container"
	"github.com/isiin/tbex/internal/env"
	"github.com/isiin/tbex/internal/exporter/exportbin"
	"github.com/isiin/tbex/internal/manifest"

	"github.com/spf13/cobra"
)

func NewBinCmd(cfg *env.EnvConfig, m *manifest.Manifest) *cobra.Command {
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
