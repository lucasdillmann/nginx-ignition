package ratelimit

import (
	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
)

func newRateLimitRequestDTO() rateLimitRequestDTO {
	return rateLimitRequestDTO{
		Name:                "API rate limit",
		Enabled:             true,
		DryRun:              false,
		NoDelay:             true,
		LogLevel:            ratelimit.WarnLogLevel,
		TrackingMode:        ratelimit.BinaryRemoteAddrTrackingMode,
		RateLimit:           10,
		RateUnit:            ratelimit.SecondRateUnit,
		Burst:               0,
		ZoneSizeMB:          10,
		RejectionStatusCode: 429,
	}
}

func newRateLimit() *ratelimit.RateLimit {
	return &ratelimit.RateLimit{
		ID:                  uuid.New(),
		Name:                "API rate limit",
		Enabled:             true,
		DryRun:              false,
		NoDelay:             true,
		LogLevel:            ratelimit.WarnLogLevel,
		TrackingMode:        ratelimit.BinaryRemoteAddrTrackingMode,
		RateLimit:           10,
		RateUnit:            ratelimit.SecondRateUnit,
		Burst:               0,
		ZoneSizeMB:          10,
		RejectionStatusCode: 429,
	}
}
