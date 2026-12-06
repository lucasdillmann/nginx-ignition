package ratelimit

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func Test_converter(t *testing.T) {
	t.Run("toDomain maps request to domain", func(t *testing.T) {
		id := uuid.New()
		dto := newRateLimitRequestDTO()

		domain := toDomain(id, &dto)

		assert.Equal(t, id, domain.ID)
		assert.Equal(t, dto.Name, domain.Name)
		assert.Equal(t, dto.RateLimit, domain.RateLimit)
		assert.Equal(t, dto.Burst, domain.Burst)
		assert.Equal(t, dto.ZoneSizeMB, domain.ZoneSizeMB)
		assert.Equal(t, dto.RejectionStatusCode, domain.RejectionStatusCode)
		assert.Equal(t, dto.Enabled, domain.Enabled)
		assert.Equal(t, dto.DryRun, domain.DryRun)
		assert.Equal(t, dto.NoDelay, domain.NoDelay)
	})

	t.Run("toResponseDTO maps domain to response", func(t *testing.T) {
		domain := newRateLimit()

		response := toResponseDTO(domain)

		assert.Equal(t, domain.ID, response.ID)
		assert.Equal(t, domain.Name, response.Name)
		assert.Equal(t, domain.RateLimit, response.RateLimit)
		assert.Equal(t, domain.RejectionStatusCode, response.RejectionStatusCode)
	})
}
