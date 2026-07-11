package cli

import (
	"errors"

	"github.com/jimmymalark/go-service-template/internal/config"
	"github.com/spf13/cobra"
)

// newConfigInitCommand creates the `config init` command.
//
// The command generates a new configuration file using go-service-template's default
// settings.
//
// Existing configuration files are never overwritten unless the --force flag
// is provided.
func (c *CLI) newConfigInitCommand() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Generate a default configuration file",
		Long: `Generate a new go-service-template configuration file.

The configuration is written to the path specified by the global
--config flag.

By default, existing configuration files are not overwritten.
Use --force to replace an existing configuration file.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.Default()

			if err := config.Save(c.ConfigFile, cfg, force); err != nil {
				if errors.Is(err, config.ErrConfigExists) {
					cmd.PrintErrf(
						"Configuration file %q already exists.\nUse --force to overwrite it.\n",
						c.ConfigFile,
					)
					return nil
				}

				return err
			}

			cmd.Printf(
				"Configuration file created successfully: %s\n",
				c.ConfigFile,
			)

			return nil
		},
	}

	cmd.Flags().BoolVar(
		&force,
		"force",
		false,
		"Overwrite an existing configuration file",
	)

	return cmd
}
