package env

import (
	"os"
	"testing"
)

func TestGetEnvironment(t *testing.T) {
	tests := []struct {
		name  string
		value string
		unset bool
		want  DeploymentEnvironment
	}{
		{name: "development", value: "development", want: DeploymentEnvironmentDevelopment},
		{name: "production", value: "production", want: DeploymentEnvironmentProduction},
		{name: "unknown value", value: "staging", want: DeploymentEnvironmentProduction},
		{name: "wrong case", value: "Development", want: DeploymentEnvironmentProduction},
		{name: "empty", value: "", want: DeploymentEnvironmentProduction},
		{name: "unset", unset: true, want: DeploymentEnvironmentProduction},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APP_ENV", tt.value)
			if tt.unset {
				os.Unsetenv("APP_ENV")
			}
			if got := GetEnvironment(); got != tt.want {
				t.Errorf("GetEnvironment() = %q, want %q", got, tt.want)
			}
		})
	}
}
