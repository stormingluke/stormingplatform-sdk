package main

import (
	"context"
	"dagger/stormingplatform-sdk/internal/dagger"
	"fmt"
	"strings"
)

// tursoTokenOrDefault returns the given token if non-nil, otherwise falls back to m.TursoToken.
func (m *StormingplatformSdk) tursoTokenOrDefault(token *dagger.Secret) *dagger.Secret {
	if token != nil {
		return token
	}
	return m.TursoToken
}

// tursoShell runs a SQL statement against a Turso database and returns stdout.
func (m *StormingplatformSdk) tursoShell(ctx context.Context, token *dagger.Secret, dbName string, sql string) (string, error) {
	t := m.tursoTokenOrDefault(token)
	if t == nil {
		return "", fmt.Errorf("turso token required: set --turso-token on constructor or pass explicitly")
	}
	return m.cliContainer().
		WithSecretVariable("TURSO_API_TOKEN", t).
		WithExec([]string{"turso", "db", "shell", dbName, sql}).
		Stdout(ctx)
}

// InitStateDb provisions a Turso database and seeds its schema.
func (m *StormingplatformSdk) InitStateDb(
	ctx context.Context,
	// Turso API token (uses constructor value if not provided)
	// +optional
	tursoToken *dagger.Secret,
	// Database name
	// +optional
	dbName string,
	// SQL schema file to apply
	schemaFile *dagger.File,
) (string, error) {
	t := m.tursoTokenOrDefault(tursoToken)
	if t == nil {
		return "", fmt.Errorf("turso token required")
	}

	if dbName == "" {
		dbName = m.StateDB
	}

	if _, err := m.ProvisionTurso(ctx, t, dbName, "default"); err != nil {
		return "", fmt.Errorf("provision state db: %w", err)
	}

	if _, err := m.SeedTurso(ctx, t, dbName, schemaFile); err != nil {
		return "", fmt.Errorf("seed state db: %w", err)
	}

	return fmt.Sprintf("state database %s initialized", dbName), nil
}

// RecordDeployment records a deployment event in the state database.
func (m *StormingplatformSdk) RecordDeployment(
	ctx context.Context,
	// Turso API token (uses constructor value if not provided)
	// +optional
	tursoToken *dagger.Secret,
	// Service name
	serviceName string,
	// Deployment status (in_progress, success, failed)
	status string,
	// Image digest or reference
	// +optional
	imageDigest string,
	// Error message if failed
	// +optional
	errorMessage string,
) (string, error) {
	completedAt := "NULL"
	if status == "success" || status == "failed" {
		completedAt = "datetime('now')"
	}

	sql := fmt.Sprintf(
		`INSERT INTO deployments (service_name, status, image_digest, error_message, completed_at) VALUES ('%s', '%s', '%s', '%s', %s);`,
		serviceName, status, imageDigest, errorMessage, completedAt,
	)
	return m.tursoShell(ctx, tursoToken, m.StateDB, sql)
}

// RecordInfrastructure records a provisioned infrastructure resource.
func (m *StormingplatformSdk) RecordInfrastructure(
	ctx context.Context,
	// Turso API token (uses constructor value if not provided)
	// +optional
	tursoToken *dagger.Secret,
	// Resource type (turso_db, tigris_bucket, fly_app, fly_volume)
	resourceType string,
	// Resource name
	resourceName string,
	// Associated service name
	// +optional
	serviceName string,
) (string, error) {
	sql := fmt.Sprintf(
		`INSERT INTO infrastructure (resource_type, resource_name, service_name) VALUES ('%s', '%s', '%s') ON CONFLICT(resource_type, resource_name) DO NOTHING;`,
		resourceType, resourceName, serviceName,
	)
	return m.tursoShell(ctx, tursoToken, m.StateDB, sql)
}

// InfraExists checks if an infrastructure resource exists in the state database.
func (m *StormingplatformSdk) InfraExists(
	ctx context.Context,
	// Turso API token (uses constructor value if not provided)
	// +optional
	tursoToken *dagger.Secret,
	// Resource type
	resourceType string,
	// Resource name
	resourceName string,
) (bool, error) {
	sql := fmt.Sprintf(
		`SELECT COUNT(*) FROM infrastructure WHERE resource_type='%s' AND resource_name='%s';`,
		resourceType, resourceName,
	)
	out, err := m.tursoShell(ctx, tursoToken, m.StateDB, sql)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "0", nil
}

// RecordConfigGeneration records a config generation event with content hash.
func (m *StormingplatformSdk) RecordConfigGeneration(
	ctx context.Context,
	// Turso API token (uses constructor value if not provided)
	// +optional
	tursoToken *dagger.Secret,
	// Config type identifier
	configType string,
	// SHA-256 hash of generated content
	contentHash string,
	// SHA-256 hash of services that contributed
	servicesHash string,
) (string, error) {
	sql := fmt.Sprintf(
		`INSERT INTO config_generations (config_type, content_hash, services_hash) VALUES ('%s', '%s', '%s');`,
		configType, contentHash, servicesHash,
	)
	return m.tursoShell(ctx, tursoToken, m.StateDB, sql)
}

// GetLastConfigHash retrieves the most recent content hash for a config type.
func (m *StormingplatformSdk) GetLastConfigHash(
	ctx context.Context,
	// Turso API token (uses constructor value if not provided)
	// +optional
	tursoToken *dagger.Secret,
	// Config type
	configType string,
) (string, error) {
	sql := fmt.Sprintf(
		`SELECT content_hash FROM config_generations WHERE config_type='%s' ORDER BY id DESC LIMIT 1;`,
		configType,
	)
	out, err := m.tursoShell(ctx, tursoToken, m.StateDB, sql)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}
