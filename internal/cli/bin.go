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
		Short:   "Create a wrapper script for a command in the current container",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				cmd.Help()
				cmd.Println()
				return errors.New("BIN_PATH is required")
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
		"directory path where the binary wrapper will be exported")
	cmd.Flags().StringVar(
		&extraFlags,
		"extra-flags",
		"",
		"extra flags to append to the wrapped command")
	cmd.Flags().BoolVar(
		&sudo,
		"sudo",
		false,
		"run the exported command with sudo inside the container")
	return cmd
}
