package provider

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
)

func Test_rateLimitZoneName(t *testing.T) {
	id := uuid.MustParse("08c8430a-661d-4034-893d-4c31278f99e8")
	name := rateLimitZoneName(&ratelimit.RateLimit{ID: id})
	assert.Equal(t, "rate_limit_08c8430a661d4034893d4c31278f99e8", name)
}

func Test_buildRateLimitConfig(t *testing.T) {
	id := uuid.New()
	zone := ratelimit.RateLimit{
		ID:                  id,
		Enabled:             true,
		NoDelay:             true,
		Burst:               5,
		DryRun:              true,
		RejectionStatusCode: 429,
		LogLevel:            ratelimit.WarnLogLevel,
	}

	t.Run("empty when no ids", func(t *testing.T) {
		assert.Equal(t, "", buildRateLimitConfig([]ratelimit.RateLimit{zone}, nil))
	})

	t.Run("emits limit_req plus per-context flags from first zone", func(t *testing.T) {
		out := buildRateLimitConfig([]ratelimit.RateLimit{zone}, []uuid.UUID{id})

		assert.Contains(t, out, "limit_req zone="+rateLimitZoneName(&zone)+" burst=5 nodelay;")
		assert.Contains(t, out, "burst=5 nodelay;")
		assert.Contains(t, out, "limit_req_status 429;")
		assert.Contains(t, out, "limit_req_dry_run on;")
		assert.Contains(t, out, "limit_req_log_level warn;")
	})

	t.Run("skips disabled zones", func(t *testing.T) {
		disabled := zone
		disabled.Enabled = false
		out := buildRateLimitConfig([]ratelimit.RateLimit{disabled}, []uuid.UUID{id})
		assert.Equal(t, "", out)
	})

	t.Run("omits nodelay when no-delay is false", func(t *testing.T) {
		noDelay := zone
		noDelay.NoDelay = false
		out := buildRateLimitConfig([]ratelimit.RateLimit{noDelay}, []uuid.UUID{id})
		assert.NotContains(t, out, "nodelay")
	})

	t.Run("omits burst when burst is zero", func(t *testing.T) {
		noBurst := zone
		noBurst.Burst = 0
		noBurst.NoDelay = false
		out := buildRateLimitConfig([]ratelimit.RateLimit{noBurst}, []uuid.UUID{id})
		assert.NotContains(t, out, "burst=")
		assert.Contains(t, out, "limit_req zone="+rateLimitZoneName(&noBurst)+";")
	})
}

func Test_mainConfigurationProvider_rateLimitZone(t *testing.T) {
	provider := &mainConfigurationProvider{}
	id := uuid.New()
	zone := ratelimit.RateLimit{
		ID:                  id,
		Enabled:             true,
		Name:                "x",
		RateLimit:           10,
		RateUnit:            ratelimit.SecondRateUnit,
		ZoneSizeMB:          10,
		TrackingMode:        ratelimit.BinaryRemoteAddrTrackingMode,
		RejectionStatusCode: 429,
		LogLevel:            ratelimit.WarnLogLevel,
	}

	result := provider.getRateLimitZoneDefinitions([]ratelimit.RateLimit{zone})

	assert.Contains(
		t,
		result,
		"limit_req_zone $binary_remote_addr zone="+rateLimitZoneName(&zone)+":10m rate=10r/s;",
	)
}

func Test_mainConfigurationProvider_rateLimitZone_customKey(t *testing.T) {
	provider := &mainConfigurationProvider{}
	id := uuid.New()
	key := "$remote_addr:$http_x_forwarded_for"
	zone := ratelimit.RateLimit{
		ID:                  id,
		Enabled:             true,
		Name:                "x",
		RateLimit:           10,
		RateUnit:            ratelimit.SecondRateUnit,
		ZoneSizeMB:          10,
		TrackingMode:        ratelimit.CustomTrackingMode,
		CustomTrackingKey:   &key,
		RejectionStatusCode: 429,
		LogLevel:            ratelimit.WarnLogLevel,
	}

	result := provider.getRateLimitZoneDefinitions([]ratelimit.RateLimit{zone})

	assert.Contains(t, result, "limit_req_zone $remote_addr:$http_x_forwarded_for zone=")
}
