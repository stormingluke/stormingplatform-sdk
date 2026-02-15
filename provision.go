package main

import (
	"context"
	"dagger/stormingplatform-sdk/internal/dagger"
	"fmt"
	"strings"
)

// ProvisionTigris creates a Tigris S3-compatible storage bucket if it does not exist.
func (m *StormingplatformSdk) ProvisionTigris(
	ctx context.Context,
	// Fly.io API token (Tigris is provisioned via Fly)
	flyToken *dagger.Secret,
	// Bucket name to create
	bucketName string,
) (string, error) {
	out, err := m.FlyCtl(flyToken).
		WithExec([]string{"flyctl", "storage", "list", "--json"}).
		Stdout(ctx)
	if err == nil && strings.Contains(out, bucketName) {
		return fmt.Sprintf("tigris bucket %s already exists", bucketName), nil
	}

	return m.FlyCtl(flyToken).
		WithExec([]string{
			"flyctl", "storage", "create",
			"--name", bucketName,
			"--org", m.FlyOrg,
			"--public", "false",
		}).
		Stdout(ctx)
}

// ProvisionTurso creates a Turso database if it does not exist.
func (m *StormingplatformSdk) ProvisionTurso(
	ctx context.Context,
	// Turso API token
	tursoToken *dagger.Secret,
	// Database name
	dbName string,
	// Turso group name
	// +optional
	// +default="default"
	group string,
) (string, error) {
	ctr := m.cliContainer().
		WithSecretVariable("TURSO_API_TOKEN", tursoToken)

	out, err := ctr.
		WithExec([]string{"turso", "db", "list", "--json"}).
		Stdout(ctx)
	if err == nil && strings.Contains(out, dbName) {
		return fmt.Sprintf("turso database %s already exists", dbName), nil
	}

	return ctr.
		WithExec([]string{
			"turso", "db", "create", dbName,
			"--group", group,
		}).
		Stdout(ctx)
}

// SeedTurso applies a SQL schema file to a Turso database.
func (m *StormingplatformSdk) SeedTurso(
	ctx context.Context,
	// Turso API token
	tursoToken *dagger.Secret,
	// Database name
	dbName string,
	// SQL schema file to apply
	schemaFile *dagger.File,
) (string, error) {
	return m.cliContainer().
		WithSecretVariable("TURSO_API_TOKEN", tursoToken).
		WithMountedFile("/schema.sql", schemaFile).
		WithExec([]string{
			"sh", "-c", fmt.Sprintf("turso db shell %s < /schema.sql", dbName),
		}).
		Stdout(ctx)
}
