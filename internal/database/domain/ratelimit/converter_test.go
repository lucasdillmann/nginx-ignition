package ratelimit

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
)

func Test_converter(t *testing.T) {
	t.Run("toDomain maps all fields", func(t *testing.T) {
		model := toModel(newRateLimit())
		domain := toDomain(&model)

		assert.Equal(t, model.ID, domain.ID)
		assert.Equal(t, model.Name, domain.Name)
		assert.Equal(t, model.Enabled, domain.Enabled)
		assert.Equal(t, model.DryRun, domain.DryRun)
		assert.Equal(t, model.NoDelay, domain.NoDelay)
		assert.Equal(t, ratelimit.LogLevel(model.LogLevel), domain.LogLevel)
		assert.Equal(t, ratelimit.TrackingMode(model.TrackingMode), domain.TrackingMode)
		assert.Equal(t, model.RateLimit, domain.RateLimit)
		assert.Equal(t, ratelimit.RateUnit(model.RateUnit), domain.RateUnit)
		assert.Equal(t, model.Burst, domain.Burst)
		assert.Equal(t, model.ZoneSizeMB, domain.ZoneSizeMB)
		assert.Equal(t, model.RejectionStatusCode, domain.RejectionStatusCode)
	})
}
