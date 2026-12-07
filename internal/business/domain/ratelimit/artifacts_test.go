package ratelimit

import (
	"github.com/google/uuid"
)

func newRateLimit() *RateLimit {
	return &RateLimit{
		ID:                  uuid.New(),
		Name:                "API rate limit",
		Enabled:             true,
		DryRun:              false,
		NoDelay:             true,
		LogLevel:            WarnLogLevel,
		TrackingMode:        BinaryRemoteAddrTrackingMode,
		CustomTrackingKey:   nil,
		RateLimit:           DefaultRateLimit,
		RateUnit:            SecondRateUnit,
		Burst:               DefaultBurst,
		ZoneSizeMB:          DefaultZoneSizeMB,
		RejectionStatusCode: DefaultRejectionStatus,
	}
}
