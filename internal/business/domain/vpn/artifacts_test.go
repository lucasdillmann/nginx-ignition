package vpn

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

func newVPN() *VPN {
	return &VPN{
		ID:         uuid.New(),
		Name:       "test",
		Driver:     "tailscale",
		Enabled:    true,
		Parameters: map[string]any{},
	}
}
