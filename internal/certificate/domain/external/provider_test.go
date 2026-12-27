package external

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/dynamicfields"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/validation"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/certificate"
)

func newTestPathValidator() *pathvalidator.Validator {
	return pathvalidator.New(configuration.NewWithOverrides(map[string]string{
		"nginx-ignition.nginx.config-path":  "/srv/nginx",
		"nginx-ignition.vpn.config-path":    "/srv/vpn",
		"nginx-ignition.database.data-path": "/srv/data",
	}))
}

func Test_provider(t *testing.T) {
	t.Run("dynamic fields are path fields", func(t *testing.T) {
		fields := newProvider(newTestPathValidator()).DynamicFields(t.Context())

		require.Len(t, fields, 3)
		for _, field := range fields {
			assert.Equal(t, dynamicfields.PathType, field.Type)
		}
	})

	t.Run("issue rejects protected paths", func(t *testing.T) {
		_, err := newProvider(newTestPathValidator()).Issue(t.Context(), &certificate.IssueRequest{
			DomainNames: []string{"example.com"},
			ProviderID:  providerID,
			Parameters: map[string]any{
				publicKeyPathFieldID:  "/srv/nginx/public.pem",
				privateKeyPathFieldID: "/srv/data/private.pem",
			},
		})

		require.Error(t, err)
		var consistencyErr *validation.ConsistencyError
		require.ErrorAs(t, err, &consistencyErr)

		found := false
		for _, violation := range consistencyErr.Violations {
			if violation.Message.Key == i18n.K.CoreCommonPathNotAllowed {
				found = true
				break
			}
		}

		assert.True(t, found)
	})
}
