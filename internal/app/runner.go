package app

import "context"

// Runner represents the lifecycle of a long-running go-service-template component.
//
// A Runner encapsulates the behavior required to start and gracefully stop
// a process. Implementations are expected to block in Run until the process
// exits or encounters a fatal error.
//
// The interface allows the CLI to manage different executable components
// (such as the HTTP server, background workers, or future services)
// without depending on their concrete implementations.
type Runner interface {
	// Run starts the component and blocks until it exits.
	Run() error

	// Shutdown requests a graceful shutdown of the component.
	//
	// Implementations should stop accepting new work, allow existing work
	// to complete when possible, and release any allocated resources before
	// returning.
	Shutdown(ctx context.Context) error
}
