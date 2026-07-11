package cli

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jimmymalark/go-service-template/internal/app"
	"github.com/jimmymalark/go-service-template/internal/config"
	"github.com/spf13/cobra"
)

// newServeCommand creates the `serve` command.
//
// The serve command is the primary entry point for running the go-service-template
// server. It loads the application configuration, constructs the application,
// starts the HTTP server, waits for an operating system termination signal,
// and performs a graceful shutdown before exiting.
//
// The command blocks until the process receives an interrupt signal such as
// Ctrl+C or SIGTERM.
func (c *CLI) newServeCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start the go-service-template server",
		RunE:  c.serve,
	}
}

// serve executes the complete server lifecycle.
//
// The lifecycle consists of:
//
//  1. Loading the application configuration.
//  2. Constructing the application.
//  3. Starting the HTTP server.
//  4. Waiting for a termination signal.
//  5. Gracefully shutting down the application.
//
// The method returns an error if any stage of the lifecycle fails.
func (c *CLI) serve(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(c.ConfigFile)
	if err != nil {
		return err
	}

	application := app.New(cfg)

	c.startApplication(cmd, application)

	<-c.waitForShutdown()

	return c.shutdownApplication(application)
}

// startApplication starts the go-service-template application in a separate goroutine.
//
// The HTTP server blocks while serving requests. Running it inside a goroutine
// allows the current goroutine to continue waiting for operating system
// signals.
//
// Unexpected server errors are written to Cobra's standard error stream.
func (c *CLI) startApplication(
	cmd *cobra.Command,
	application app.Runner,
) {
	go func() {
		if err := application.Run(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {

			cmd.PrintErrln(err)
		}
	}()
}

// waitForShutdown registers for operating system termination signals and
// returns a channel that is notified when one is received.
//
// The server listens for:
//
//   - os.Interrupt (Ctrl+C)
//   - syscall.SIGTERM (Docker, systemd, Kubernetes)
//
// The caller blocks until a value is received from the returned channel.
func (c *CLI) waitForShutdown() <-chan os.Signal {
	quit := make(chan os.Signal, 1)

	signal.Notify(
		quit,
		os.Interrupt,
		syscall.SIGTERM,
	)

	return quit
}

// shutdownApplication gracefully stops the running application.
//
// A timeout of ten seconds is provided to allow active HTTP requests to
// complete before the server is forced to terminate.
//
// The timeout prevents shutdown from blocking indefinitely if the application
// becomes unresponsive.
func (c *CLI) shutdownApplication(
	application app.Runner,
) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	return application.Shutdown(ctx)
}
