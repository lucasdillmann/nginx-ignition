package ratelimit

import (
	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type rateLimitModel struct {
	bun.BaseModel `bun:"rate_limit"`

	CustomTrackingKey   *string   `bun:"custom_tracking_key"`
	Name                string    `bun:"name,unique,notnull"`
	TrackingMode        string    `bun:"tracking_mode,notnull"`
	RateUnit            string    `bun:"rate_unit,notnull"`
	LogLevel            string    `bun:"log_level,notnull"`
	ID                  uuid.UUID `bun:"id,pk"`
	RateLimit           int       `bun:"rate_limit,notnull"`
	Burst               int       `bun:"burst,notnull"`
	ZoneSizeMB          int       `bun:"zone_size_mb,notnull"`
	RejectionStatusCode int       `bun:"rejection_status_code,notnull"`
	Enabled             bool      `bun:"enabled,notnull"`
	DryRun              bool      `bun:"dry_run,notnull"`
	NoDelay             bool      `bun:"no_delay,notnull"`
}
