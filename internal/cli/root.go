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

func NewRootCmd(env *env.Env, m *manifest.Manifest) *cobra.Command {
	var v bool
	var cmd = &cobra.Command{
		Use:           "tbex",
		Short:         "A small utility that brings distrobox-export-like capabilities to Toolbx.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Run: func(cmd *cobra.Command, _ []string) {
			if v {
				var version = "unknown"
				if info, ok := debug.ReadBuildInfo(); ok {
					version = info.Main.Version
				}
				cmd.Println("tbex", version)
				return
			}
			_ = cmd.Help()
		},
	}
	cmd.AddCommand(
		NewAppCmd(env, m),
		NewBinCmd(env, m),
		NewUnexportCmd(env, m),
		NewListCmd(env, m),
		NewHostCmd(env, m),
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
	env, err := env.New(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err = storage.PrepareAppDir(); err != nil {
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

	if err = NewRootCmd(env, m).ExecuteContext(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
