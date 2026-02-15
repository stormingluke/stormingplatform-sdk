package main

import (
	"context"
	"dagger/stormingplatform-sdk/internal/dagger"
	"fmt"
)

// BuildCLIContainer builds the CLI tools container with turso, flyctl, jq, and curl.
// Used internally by FlyCtl, ProvisionTurso, and other CLI-based functions.
func (m *StormingplatformSdk) BuildCLIContainer() *dagger.Container {
	return dag.Container(dagger.ContainerOpts{Platform: "linux/amd64"}).
		From(DebianSlimImage).
		WithExec([]string{"apt-get", "update"}).
		WithExec([]string{
			"apt-get", "install", "-y", "--no-install-recommends",
			"ca-certificates", "curl", "jq", "unzip", "xz-utils",
		}).
		WithExec([]string{"rm", "-rf", "/var/lib/apt/lists/*"}).
		WithExec([]string{"sh", "-c", "curl -fsSL https://fly.io/install.sh | FLYCTL_INSTALL=/usr/local sh"}).
		WithExec([]string{"sh", "-c", "curl -sSfL https://get.tur.so/install.sh | bash && mv /root/.turso/turso /usr/local/bin/turso && rm -rf /root/.turso"}).
		WithExec([]string{"flyctl", "version"}).
		WithExec([]string{"turso", "--version"}).
		WithEntrypoint([]string{"/bin/bash"})
}

// PublishCLIContainer builds and pushes the CLI tools container to a container registry.
func (m *StormingplatformSdk) PublishCLIContainer(
	ctx context.Context,
	// Registry authentication token (e.g. GitHub token with packages:write)
	registryToken *dagger.Secret,
	// Full registry reference (e.g. ghcr.io/yourorg/cli-tools)
	registryRef string,
	// Registry username for authentication
	registryUser string,
	// Registry hostname for authentication (e.g. ghcr.io)
	registryHost string,
	// Image tag
	// +optional
	// +default="latest"
	tag string,
) (string, error) {
	ref := fmt.Sprintf("%s:%s", registryRef, tag)
	return m.BuildCLIContainer().
		WithRegistryAuth(registryHost, registryUser, registryToken).
		Publish(ctx, ref)
}

// cliContainer returns the CLI tools container for internal use.
func (m *StormingplatformSdk) cliContainer() *dagger.Container {
	return m.BuildCLIContainer()
}

// GoBuilder returns a Go builder container with module and build caching.
// Useful for building Go services with standard caching patterns.
func (m *StormingplatformSdk) GoBuilder(
	// Go source directory (must contain go.mod)
	source *dagger.Directory,
) *dagger.Container {
	return dag.Container().
		From(GoBuilderImage).
		WithMountedCache("/go/pkg/mod", dag.CacheVolume("go-mod")).
		WithMountedCache("/root/.cache/go-build", dag.CacheVolume("go-build")).
		WithDirectory("/src", source).
		WithWorkdir("/src").
		WithEnvVariable("CGO_ENABLED", "0").
		WithEnvVariable("GOOS", "linux")
}

// DebianSlim returns a minimal Debian container suitable for production deployments.
func (m *StormingplatformSdk) DebianSlim() *dagger.Container {
	return dag.Container().
		From(DebianSlimImage).
		WithExec([]string{"apt-get", "update"}).
		WithExec([]string{"apt-get", "install", "-y", "--no-install-recommends", "ca-certificates", "tzdata"}).
		WithExec([]string{"rm", "-rf", "/var/lib/apt/lists/*"})
}
