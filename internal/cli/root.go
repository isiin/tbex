package cli

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/isiin/tbex/internal/env"
	"github.com/isiin/tbex/internal/manifest"
	"github.com/isiin/tbex/internal/storage"

	"github.com/spf13/cobra"
)

func NewRootCmd(cfg *env.EnvConfig, m *manifest.Manifest) *cobra.Command {
	var v bool
	var cmd = &cobra.Command{
		Use:           "tbex",
		Short:         "A small utility that brings distrobox-export-like capabilities to Toolbx.",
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
		NewAppCmd(cfg, m),
		NewBinCmd(cfg, m),
		NewUnexportCmd(cfg, m),
		NewListCmd(cfg, m),
		NewHostCmd(cfg, m),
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

	cfg, err := env.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := storage.PrepareAppDir(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	path, err := storage.ManifestPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to locate manifest path: %v\n", err)
		os.Exit(1)
	}

	m, err := manifest.New(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := NewRootCmd(cfg, m).ExecuteContext(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
