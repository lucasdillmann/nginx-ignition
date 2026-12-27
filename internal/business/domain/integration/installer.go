package integration

import (
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/container"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
)

func Install() error {
	return container.Provide(newCommands)
}

func newCommands(
	repository Repository,
	pathValidator *pathvalidator.Validator,
) Commands {
	drivers := func() []Driver {
		return container.Get[[]Driver]()
	}

	return newService(repository, drivers, pathValidator)
}
