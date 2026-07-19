package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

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
				_ = cmd.Help()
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
			binPath := args[0]
			targetPath, err := validateExportBinPath(exportPath, binPath)
			if err != nil {
				return err
			}
			if err := exportbin.Run(cmd.Context(), m,
				exportbin.Param{
					ContID:      cfg.ContID,
					BinPath:     binPath,
					TargetPath:  targetPath,
					ExtraFlags:  extraFlags,
					Sudo:        sudo,
					ToolboxPath: cfg.HostToolboxPath,
				}); err != nil {
				return err
			}
			fmt.Printf("Successfully exported %s\n", binPath)
			for _, d := range m.Containers[cfg.ContID][binPath].Files {
				fmt.Printf("- %s\n", d)
			}
			return nil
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

func validateExportBinPath(exportPath, binPath string) (targetPath string, err error) {
	if exportPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		exportPath = filepath.Join(home, ".local/bin")
	}
	targetPath = filepath.Join(exportPath, filepath.Base(binPath))

	// check export directory
	if f, err := os.Stat(exportPath); err == nil {
		if !f.IsDir() {
			return "", fmt.Errorf("export path %s is not a directory", exportPath)
		}
	} else {
		return "", fmt.Errorf("export path %s is invalid: %w", exportPath, err)
	}

	// check targetPath
	if _, err := os.Lstat(targetPath); err == nil {
		return "", fmt.Errorf("file %s already exists, please remove or unexport it", targetPath)
	} else {
		if !os.IsNotExist(err) {
			return "", fmt.Errorf("target path %s is invalid: %w", exportPath, err)
		}
	}
	return targetPath, nil
}
