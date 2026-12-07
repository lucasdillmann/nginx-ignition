package ratelimit

import (
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
)

func toDomain(model *rateLimitModel) ratelimit.RateLimit {
	return ratelimit.RateLimit{
		ID:                  model.ID,
		Name:                model.Name,
		Enabled:             model.Enabled,
		DryRun:              model.DryRun,
		NoDelay:             model.NoDelay,
		LogLevel:            ratelimit.LogLevel(model.LogLevel),
		TrackingMode:        ratelimit.TrackingMode(model.TrackingMode),
		CustomTrackingKey:   model.CustomTrackingKey,
		RateLimit:           model.RateLimit,
		RateUnit:            ratelimit.RateUnit(model.RateUnit),
		Burst:               model.Burst,
		ZoneSizeMB:          model.ZoneSizeMB,
		RejectionStatusCode: model.RejectionStatusCode,
	}
}

func toModel(domain *ratelimit.RateLimit) rateLimitModel {
	return rateLimitModel{
		ID:                  domain.ID,
		Name:                domain.Name,
		Enabled:             domain.Enabled,
		DryRun:              domain.DryRun,
		NoDelay:             domain.NoDelay,
		LogLevel:            string(domain.LogLevel),
		TrackingMode:        string(domain.TrackingMode),
		CustomTrackingKey:   domain.CustomTrackingKey,
		RateLimit:           domain.RateLimit,
		RateUnit:            string(domain.RateUnit),
		Burst:               domain.Burst,
		ZoneSizeMB:          domain.ZoneSizeMB,
		RejectionStatusCode: domain.RejectionStatusCode,
	}
}
