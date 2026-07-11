package cli

import (
	"github.com/jimmymalark/go-service-template/internal/config"
	"github.com/spf13/cobra"
)

func (c *CLI) newConfigValidateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Validate the configuration",

		RunE: func(cmd *cobra.Command, args []string) error {

			_, err := config.Load(c.ConfigFile)
			if err != nil {
				return err
			}

			cmd.Println("Configuration is valid.")

			return nil
		},
	}
}
