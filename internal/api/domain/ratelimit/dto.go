package ratelimit

import (
	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
)

type rateLimitRequestDTO struct {
	CustomTrackingKey   *string                `json:"customTrackingKey"`
	Name                string                 `json:"name"`
	TrackingMode        ratelimit.TrackingMode `json:"trackingMode"`
	RateUnit            ratelimit.RateUnit     `json:"rateUnit"`
	LogLevel            ratelimit.LogLevel     `json:"logLevel"`
	RateLimit           int                    `json:"rateLimit"`
	Burst               int                    `json:"burst"`
	ZoneSizeMB          int                    `json:"zoneSizeMb"`
	RejectionStatusCode int                    `json:"rejectionStatusCode"`
	Enabled             bool                   `json:"enabled"`
	DryRun              bool                   `json:"dryRun"`
	NoDelay             bool                   `json:"noDelay"`
}

type rateLimitResponseDTO struct {
	CustomTrackingKey   *string                `json:"customTrackingKey"`
	Name                string                 `json:"name"`
	TrackingMode        ratelimit.TrackingMode `json:"trackingMode"`
	RateUnit            ratelimit.RateUnit     `json:"rateUnit"`
	LogLevel            ratelimit.LogLevel     `json:"logLevel"`
	ID                  uuid.UUID              `json:"id"`
	RateLimit           int                    `json:"rateLimit"`
	Burst               int                    `json:"burst"`
	ZoneSizeMB          int                    `json:"zoneSizeMb"`
	RejectionStatusCode int                    `json:"rejectionStatusCode"`
	Enabled             bool                   `json:"enabled"`
	DryRun              bool                   `json:"dryRun"`
	NoDelay             bool                   `json:"noDelay"`
}
