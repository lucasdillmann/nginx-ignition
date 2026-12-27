package vpn

import (
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/container"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
)

func Install() error {
	return container.Provide(newCommands)
}

func newCommands(
	cfg *configuration.Configuration,
	repository Repository,
	pathValidator *pathvalidator.Validator,
) Commands {
	return newService(
		cfg,
		repository,
		func() []Driver {
			return container.Get[[]Driver]()
		},
		pathValidator,
	)
}
