package ratelimit

import (
	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
)

func toDomain(id uuid.UUID, dto *rateLimitRequestDTO) *ratelimit.RateLimit {
	return &ratelimit.RateLimit{
		ID:                  id,
		Name:                dto.Name,
		Enabled:             dto.Enabled,
		DryRun:              dto.DryRun,
		NoDelay:             dto.NoDelay,
		LogLevel:            dto.LogLevel,
		TrackingMode:        dto.TrackingMode,
		CustomTrackingKey:   dto.CustomTrackingKey,
		RateLimit:           dto.RateLimit,
		RateUnit:            dto.RateUnit,
		Burst:               dto.Burst,
		ZoneSizeMB:          dto.ZoneSizeMB,
		RejectionStatusCode: dto.RejectionStatusCode,
	}
}

func toResponseDTO(domain *ratelimit.RateLimit) rateLimitResponseDTO {
	return rateLimitResponseDTO{
		ID:                  domain.ID,
		Name:                domain.Name,
		Enabled:             domain.Enabled,
		DryRun:              domain.DryRun,
		NoDelay:             domain.NoDelay,
		LogLevel:            domain.LogLevel,
		TrackingMode:        domain.TrackingMode,
		CustomTrackingKey:   domain.CustomTrackingKey,
		RateLimit:           domain.RateLimit,
		RateUnit:            domain.RateUnit,
		Burst:               domain.Burst,
		ZoneSizeMB:          domain.ZoneSizeMB,
		RejectionStatusCode: domain.RejectionStatusCode,
	}
}
