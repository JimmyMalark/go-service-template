package cli

import "github.com/spf13/cobra"

func (c *CLI) Root() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "go-service-template",
		Short: "go-service-template media server",
	}

	cmd.PersistentFlags().StringVar(
		&c.ConfigFile,
		"config",
		c.ConfigFile,
		"Path to the configuration file",
	)

	cmd.AddCommand(
		c.newServeCommand(),
		c.newConfigCommand(),
	)

	return cmd
}
