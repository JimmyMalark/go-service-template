package cli

type CLI struct {
	ConfigFile string
}

func New() *CLI {
	return &CLI{
		ConfigFile: "config.yaml",
	}
}
