package letsencrypt

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/dynamicfields"
	"github.com/lucasdillmann/nginx-ignition/internal/certificate/domain/letsencrypt/dns"
)

func Test_providers(t *testing.T) {
	t.Run("matches the number of provider packages on disk", func(t *testing.T) {
		entries, err := os.ReadDir("./dns")
		require.NoError(t, err)

		packageCount := 0

		for _, entry := range entries {
			if entry.IsDir() {
				packageCount++
			}
		}

		assert.Equal(
			t,
			packageCount,
			len(providers),
			"every package under ./dns must be registered in the providers list",
		)
	})

	t.Run("has unique IDs", func(t *testing.T) {
		seen := make(map[string]int, len(providers))

		for index, provider := range providers {
			if previous, duplicated := seen[provider.ID()]; duplicated {
				t.Errorf(
					"duplicated provider ID %q at indexes %d and %d",
					provider.ID(),
					previous,
					index,
				)

				continue
			}

			seen[provider.ID()] = index
		}
	})
}

func Test_providers_pathFieldTypes(t *testing.T) {
	expectedFields := map[string]string{
		"ACME_DNS":     "acmednsStoragePath",
		"INFOBLOX":     "infobloxCaCertificate",
		"TRANSIP":      "transIpPrivateKeyPath",
		"HYPERONE":     "hyperOnePassportLocation",
		"EXEC_PROGRAM": "execProgram",
	}

	for providerID, fieldID := range expectedFields {
		t.Run(providerID, func(t *testing.T) {
			var provider dns.Provider
			for _, candidate := range providers {
				if candidate.ID() == providerID {
					provider = candidate
					break
				}
			}
			require.NotNil(t, provider)

			var fieldType dynamicfields.Type
			for _, field := range provider.DynamicFields(t.Context()) {
				if field.ID == fieldID {
					fieldType = field.Type
					break
				}
			}

			assert.Equal(t, dynamicfields.PathType, fieldType)
		})
	}
}
