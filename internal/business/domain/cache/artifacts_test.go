package cache

import (
	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
)

func newTestPathValidator() *pathvalidator.Validator {
	return pathvalidator.New(configuration.New())
}

func newCache() *Cache {
	return &Cache{
		ID:                       uuid.New(),
		Name:                     "Default Cache",
		MinimumUsesBeforeCaching: 1,
		InactiveSeconds:          nil,
		MaximumSizeMB:            nil,
		StoragePath:              nil,
		ConcurrencyLock: ConcurrencyLock{
			Enabled: false,
		},
		AllowedMethods: nil,
		UseStale:       nil,
		Durations:      nil,
	}
}
