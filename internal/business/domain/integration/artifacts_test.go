package integration

import (
	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
)

func newTestPathValidator() *pathvalidator.Validator {
	return pathvalidator.New(configuration.NewWithOverrides(map[string]string{
		"nginx-ignition.nginx.config-path":  "/srv/nginx",
		"nginx-ignition.vpn.config-path":    "/srv/vpn",
		"nginx-ignition.database.data-path": "/srv/data",
	}))
}

func newIntegration() *Integration {
	return &Integration{
		ID:         uuid.New(),
		Name:       "test",
		Driver:     "docker",
		Enabled:    true,
		Parameters: map[string]any{},
	}
}
