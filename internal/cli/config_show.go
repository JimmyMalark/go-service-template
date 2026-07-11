package cli

import (
	"github.com/jimmymalark/go-service-template/internal/config"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

func (c *CLI) newConfigShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show the effective configuration",

		RunE: func(cmd *cobra.Command, args []string) error {

			cfg, err := config.Load(c.ConfigFile)
			if err != nil {
				return err
			}

			data, err := yaml.Marshal(cfg)
			if err != nil {
				return err
			}

			cmd.Println(string(data))

			return nil
		},
	}
}
