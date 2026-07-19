package cli

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/isiin/tbex/internal/env"
	"github.com/isiin/tbex/internal/exporter/hostclean"
	"github.com/isiin/tbex/internal/manifest"

	"github.com/spf13/cobra"
)

func NewHostCmd(cfg *env.EnvConfig, m *manifest.Manifest) *cobra.Command {
	var cmd = &cobra.Command{
		Use:     "host",
		Aliases: []string{"h"},
		Short:   "Manage exported items from the host",
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
	}
	cmd.AddCommand(
		NewHostListCmd(cfg, m),
		NewHostCleanCmd(cfg, m),
	)
	return cmd
}

func NewHostListCmd(cfg *env.EnvConfig, m *manifest.Manifest) *cobra.Command {
	var l bool
	var cmd = &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List exported items across all containers",
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if cfg.IsInsideContainer {
				return errors.New("this command be run outside a container")
			}
			return nil
		},
		Run: func(cmd *cobra.Command, args []string) {
			m.Containers.ListAll(os.Stdout, l)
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

func NewHostCleanCmd(cfg *env.EnvConfig, m *manifest.Manifest) *cobra.Command {
	var y bool
	var cmd = &cobra.Command{
		Use:   "clean CONTAINER_NAME",
		Short: "Remove all exported items from the specified container",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				_ = cmd.Help()
				cmd.Println()
				return fmt.Errorf("CONTAINER_NAME is required")
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			var completions []string
			if len(args) < 1 {
				completions = slices.Collect(maps.Keys(m.Containers))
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
			contID := args[0]
			if _, exists := m.Containers[contID]; !exists {
				return fmt.Errorf("no exported applications found for container %q", contID)
			}
			if !y {
				fmt.Printf("Are you sure you want to remove all exported items for %s? (y/N): ", contID)
				var answer string
				if _, err := fmt.Scanln(&answer); err != nil {
					return err
				}
				if answer != "y" && answer != "Y" {
					fmt.Println("Canceled")
					return nil
				}
			}
			if err := hostclean.Run(cmd.Context(), m,
				hostclean.Param{ContID: contID}); err != nil {
				return err
			}
			fmt.Printf("Successfully removed %s\n", contID)
			return nil
		},
	}
	cmd.Flags().BoolVarP(
		&y,
		"yes",
		"y",
		false,
		"automatically answer yes for all confirmation prompts")
	return cmd
}
