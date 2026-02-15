// Reusable Dagger module for Fly.io platform engineering.
//
// Provides generic infrastructure functions for deploying containers on Fly.io,
// provisioning Turso databases and Tigris storage, tracking deployment state,
// and running health checks. All functions are parameterized with zero hardcoded
// infrastructure values, making this safe to use across multiple projects.

package main

import (
	"dagger/stormingplatform-sdk/internal/dagger"
)

const (
	GoBuilderImage  = "golang:1.25"
	DebianSlimImage = "debian:bookworm-slim"
	DeployPlatform  = dagger.Platform("linux/amd64")
)

type StormingplatformSdk struct {
	// Fly.io organization slug
	// +private
	FlyOrg string

	// Primary deployment region
	// +private
	Region string

	// Turso API token for state DB and provisioning
	// +private
	TursoToken *dagger.Secret

	// State database name for deployment tracking
	// +private
	StateDB string
}

func New(
	// Fly.io organization slug
	// +optional
	// +default="personal"
	flyOrg string,
	// Primary deployment region
	// +optional
	// +default="iad"
	region string,
	// Turso API token (use env:TURSO_API_TOKEN)
	// +optional
	tursoToken *dagger.Secret,
	// State database name for deployment tracking
	// +optional
	// +default="platform-state"
	stateDB string,
) *StormingplatformSdk {
	return &StormingplatformSdk{
		FlyOrg:     flyOrg,
		Region:     region,
		TursoToken: tursoToken,
		StateDB:    stateDB,
	}
}
