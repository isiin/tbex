package cli

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"github.com/isiin/tbex/internal/env"
	"github.com/isiin/tbex/internal/exporter/hostclean"
	"github.com/isiin/tbex/internal/exporter/hostlist"
	"github.com/isiin/tbex/internal/manifest"

	"github.com/spf13/cobra"
)

func NewHostCmd(cfg *env.EnvConfig) *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "host",
		Aliases: []string{"h"},
		Short:   "Management commands executed on the host",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}
	cmd.AddCommand(
		NewHostListCmd(cfg),
		NewHostCleanCmd(cfg),
	)
	return cmd
}

func NewHostListCmd(cfg *env.EnvConfig) *cobra.Command {
	var l bool
	var cmd = &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "Lists exported items across all containers.",
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if cfg.IsInsideContainer {
				return errors.New("this command be run outside a container")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return hostlist.Run(cmd.Context(),
				hostlist.Param{
					Long: l,
				})
		},
	}
	cmd.Flags().BoolVarP(
		&l,
		"long",
		"l",
		false,
		"use a long listing format")
	return cmd
}

func NewHostCleanCmd(cfg *env.EnvConfig) *cobra.Command {
	var y bool
	var cmd = &cobra.Command{
		Use:   "clean CONTAINER_NAME",
		Short: "Removes all exported files associated with the specified container.",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				cmd.Help()
				cmd.Println()
				return fmt.Errorf("CONTAINER_NAME is required")
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			var completions []string
			if len(args) < 1 {
				if m, err := manifest.New(); err == nil {
					completions = slices.Collect(maps.Keys(m.Containers))
				}
			}
			return completions, cobra.ShellCompDirectiveNoFileComp
		},
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if cfg.IsInsideContainer {
				return errors.New("this command be run outside a container")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return hostclean.Run(cmd.Context(),
				hostclean.Param{
					ContID: args[0],
					Yes:    y,
				})
		},
	}
	cmd.Flags().BoolVarP(
		&y,
		"yes",
		"y",
		false,
		"automatically answer yes for all questions")
	return cmd
}
