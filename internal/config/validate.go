package config

import (
	"fmt"
)

func (c *Config) Validate() error {
	if c.Server.Host == "" {
		return fmt.Errorf("server.host is required")
	}

	if c.Server.Port <= 0 {
		return fmt.Errorf("server.port must be greater than zero")
	}

	if c.Storage.Driver == "" {
		return fmt.Errorf("storage.driver is required")
	}

	if c.Storage.Path == "" {
		return fmt.Errorf("storage.path is required")
	}

	switch c.Logging.Level {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid logging.level %q", c.Logging.Level)
	}

	return nil
}
