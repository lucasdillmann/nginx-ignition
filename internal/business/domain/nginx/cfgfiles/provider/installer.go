package provider

import (
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/container"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/accesslist"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/certificate"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/integration"
)

func Install() error {
	return container.Provide(newProviders)
}

func newProviders(
	accessListCommands accesslist.Commands,
	certificateCommands certificate.Commands,
	integrationCommands integration.Commands,
	cfg *configuration.Configuration,
	pathValidator *pathvalidator.Validator,
) []Provider {
	return []Provider{
		newGeoIPProvider(cfg),
		newAccessListProvider(accessListCommands),
		newHostCertificateProvider(certificateCommands),
		newHostConfigurationProvider(integrationCommands, pathValidator),
		newHostRouteStaticResponseProvider(),
		newHostRouteSourceCodeProvider(),
		newMainConfigurationProvider(cfg, pathValidator),
		newMimeTypesProvider(),
		newStreamProvider(pathValidator),
	}
}
