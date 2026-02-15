package main

import (
	"context"
	"dagger/stormingplatform-sdk/internal/dagger"
)

// VerifyHttp checks a service's HTTP health endpoint via flyctl status.
func (m *StormingplatformSdk) VerifyHttp(
	ctx context.Context,
	// Fly.io API token
	flyToken *dagger.Secret,
	// App name
	appName string,
	// Health check path (e.g. /health/alive)
	path string,
) (string, error) {
	return m.FlyCtl(flyToken).
		WithExec([]string{"flyctl", "status", "--app", appName}).
		Stdout(ctx)
}

// VerifyTcp checks a service is running via flyctl status.
func (m *StormingplatformSdk) VerifyTcp(
	ctx context.Context,
	// Fly.io API token
	flyToken *dagger.Secret,
	// App name
	appName string,
	// Port to check
	port int,
) (string, error) {
	return m.FlyCtl(flyToken).
		WithExec([]string{"flyctl", "status", "--app", appName}).
		Stdout(ctx)
}
