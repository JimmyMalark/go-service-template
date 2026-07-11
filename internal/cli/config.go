package cli

import "github.com/spf13/cobra"

func (c *CLI) newConfigCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage go-service-template configuration",
	}

	cmd.AddCommand(
		c.newConfigInitCommand(),
		c.newConfigValidateCommand(),
		c.newConfigShowCommand(),
	)

	return cmd
}
