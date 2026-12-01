// Package env reports the deployment environment a service runs in, read from
// the APP_ENV environment variable.
package env

import "os"

// DeploymentEnvironment is the environment a service is deployed to.
type DeploymentEnvironment string

const (
	DeploymentEnvironmentDevelopment DeploymentEnvironment = "development"
	DeploymentEnvironmentProduction  DeploymentEnvironment = "production"
)

// GetEnvironment returns the environment named by APP_ENV. It returns
// DeploymentEnvironmentDevelopment only when APP_ENV is exactly "development".
// A missing, empty or unknown value yields DeploymentEnvironmentProduction, so
// a misconfigured deployment never runs with development behaviour.
func GetEnvironment() DeploymentEnvironment {
	if os.Getenv("APP_ENV") == string(DeploymentEnvironmentDevelopment) {
		return DeploymentEnvironmentDevelopment
	}
	return DeploymentEnvironmentProduction
}
