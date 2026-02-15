package main

import (
	"context"
	"dagger/stormingplatform-sdk/internal/dagger"
	"fmt"
	"strings"
)

// FlyCtl returns a container with the flyctl CLI authenticated via the given token.
func (m *StormingplatformSdk) FlyCtl(
	// Fly.io API token
	flyToken *dagger.Secret,
) *dagger.Container {
	return m.cliContainer().
		WithSecretVariable("FLY_API_TOKEN", flyToken).
		WithEnvVariable("FLY_ORG", m.FlyOrg)
}

// FlyAppCreate creates a Fly.io app if it does not already exist.
func (m *StormingplatformSdk) FlyAppCreate(
	ctx context.Context,
	// Fly.io API token
	flyToken *dagger.Secret,
	// App name to create
	appName string,
) (string, error) {
	out, err := m.FlyCtl(flyToken).
		WithExec([]string{"flyctl", "apps", "list", "--json"}).
		Stdout(ctx)
	if err != nil {
		return "", fmt.Errorf("list apps: %w", err)
	}

	if strings.Contains(out, fmt.Sprintf(`"%s"`, appName)) {
		return fmt.Sprintf("app %s already exists", appName), nil
	}

	return m.FlyCtl(flyToken).
		WithExec([]string{"flyctl", "apps", "create", appName, "--org", m.FlyOrg}).
		Stdout(ctx)
}

// FlyVolumeCreate creates a Fly.io volume if it does not already exist.
func (m *StormingplatformSdk) FlyVolumeCreate(
	ctx context.Context,
	// Fly.io API token
	flyToken *dagger.Secret,
	// App the volume belongs to
	appName string,
	// Volume name
	volumeName string,
	// Size in GB
	// +optional
	// +default=10
	sizeGb int,
) (string, error) {
	out, err := m.FlyCtl(flyToken).
		WithExec([]string{"flyctl", "volumes", "list", "--app", appName, "--json"}).
		Stdout(ctx)
	if err == nil && strings.Contains(out, fmt.Sprintf(`"%s"`, volumeName)) {
		return fmt.Sprintf("volume %s already exists on %s", volumeName, appName), nil
	}

	return m.FlyCtl(flyToken).
		WithExec([]string{
			"flyctl", "volumes", "create", volumeName,
			"--app", appName,
			"--region", m.Region,
			"--size", fmt.Sprintf("%d", sizeGb),
			"--yes",
		}).
		Stdout(ctx)
}

// FlySetSecrets sets secrets on a Fly.io app. Accepts key=value pairs.
func (m *StormingplatformSdk) FlySetSecrets(
	ctx context.Context,
	// Fly.io API token
	flyToken *dagger.Secret,
	// App name
	appName string,
	// Secret key-value pairs as KEY=VALUE strings
	secrets []string,
) (string, error) {
	args := []string{"flyctl", "secrets", "set", "--app", appName, "--stage"}
	args = append(args, secrets...)

	return m.FlyCtl(flyToken).
		WithExec(args).
		Stdout(ctx)
}

// FlyDeploy pushes a container image to Fly's registry and deploys it.
func (m *StormingplatformSdk) FlyDeploy(
	ctx context.Context,
	// Fly.io API token
	flyToken *dagger.Secret,
	// App name
	appName string,
	// Built container image to deploy
	image *dagger.Container,
	// fly.toml configuration file
	// +optional
	flyToml *dagger.File,
) (string, error) {
	ref, err := image.
		WithRegistryAuth("registry.fly.io", "x", flyToken).
		Publish(ctx, fmt.Sprintf("registry.fly.io/%s:latest", appName))
	if err != nil {
		return "", fmt.Errorf("push image for %s: %w", appName, err)
	}

	ctr := m.FlyCtl(flyToken)
	if flyToml != nil {
		ctr = ctr.WithMountedFile("/work/fly.toml", flyToml)
	}

	return ctr.
		WithWorkdir("/work").
		WithExec([]string{
			"flyctl", "deploy",
			"--app", appName,
			"--image", ref,
			"--yes",
		}).
		Stdout(ctx)
}

// FlyPullPush pulls a Docker Hub image and pushes it to the Fly.io registry.
// Returns the registry reference (e.g. registry.fly.io/myapp:v1.0.0).
func (m *StormingplatformSdk) FlyPullPush(
	ctx context.Context,
	// Fly.io API token
	flyToken *dagger.Secret,
	// App name (used as the registry namespace)
	appName string,
	// Source image reference (e.g. org/image:tag)
	sourceImage string,
	// Tag for the registry image
	// +optional
	// +default="latest"
	tag string,
) (string, error) {
	return dag.Container(dagger.ContainerOpts{Platform: DeployPlatform}).
		From(sourceImage).
		WithRegistryAuth("registry.fly.io", "x", flyToken).
		Publish(ctx, fmt.Sprintf("registry.fly.io/%s:%s", appName, tag))
}

// FlySSH runs a command on a Fly.io app via SSH console.
func (m *StormingplatformSdk) FlySSH(
	ctx context.Context,
	// Fly.io API token
	flyToken *dagger.Secret,
	// App name
	appName string,
	// Command to run
	command string,
) (string, error) {
	return m.FlyCtl(flyToken).
		WithExec([]string{
			"flyctl", "ssh", "console",
			"--app", appName,
			"-C", command,
		}).
		Stdout(ctx)
}
