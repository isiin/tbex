package cli

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"
	"strings"
	"github.com/isiin/tbex/internal/container"
	"github.com/isiin/tbex/internal/env"

	"github.com/spf13/cobra"
)

func NewRootCmd(cfg *env.EnvConfig) *cobra.Command {
	var v bool
	var cmd = &cobra.Command{
		Use:           "tbex",
		Short:         "A small utility that brings distrobox-export-like functionality to Toolbx.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Run: func(cmd *cobra.Command, args []string) {
			if v {
				var version string = "unknown"
				if info, ok := debug.ReadBuildInfo(); ok {
					version = info.Main.Version
				}
				fmt.Println("tbex", version)
				return
			}
			cmd.Help()
		},
	}
	cmd.AddCommand(
		NewExportCmd(cfg),
		NewUnexportCmd(cfg),
		NewListCmd(cfg),
		NewHostCmd(cfg),
	)

	cmd.Flags().BoolVarP(
		&v,
		"version",
		"v",
		false,
		"print version")
	return cmd
}

func Execute(ctx context.Context) {

	isInsideContainer := container.IsInsideContainer()
	var contID = ""
	if isInsideContainer {
		c, err := container.GetContainerName()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: failed to read container env: %v\n", err)
			os.Exit(1)
		}
		contID = strings.TrimSpace(c)
		if contID == "" {
			fmt.Fprintf(os.Stderr, "Error: failed to get container name\n")
			os.Exit(1)
		}
	}
	cfg := &env.EnvConfig{
		ContID:            contID,
		IsInsideContainer: isInsideContainer,
	}
	if err := NewRootCmd(cfg).ExecuteContext(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
