package user

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type userModel struct {
	bun.BaseModel           `bun:"user"`
	LockedUntil             *time.Time `bun:"locked_until"`
	TotpSecret              *string    `bun:"totp_secret"`
	TotpLastUsedCodes       *string    `bun:"totp_last_used_codes"`
	LogsAccessLevel         string     `bun:"logs_access_level,notnull"`
	SettingsAccessLevel     string     `bun:"settings_access_level,notnull"`
	AccessListsAccessLevel  string     `bun:"access_lists_access_level,notnull"`
	PasswordHash            string     `bun:"password_hash,notnull"`
	PasswordSalt            string     `bun:"password_salt,notnull"`
	HostsAccessLevel        string     `bun:"hosts_access_level,notnull"`
	CachesAccessLevel       string     `bun:"caches_access_level,notnull"`
	VPNsAccessLevel         string     `bun:"vpns_access_level,notnull"`
	CertificatesAccessLevel string     `bun:"certificates_access_level,notnull"`
	Name                    string     `bun:"name,notnull"`
	Username                string     `bun:"username,notnull"`
	IntegrationsAccessLevel string     `bun:"integrations_access_level,notnull"`
	UsersAccessLevel        string     `bun:"users_access_level,notnull"`
	NginxServerAccessLevel  string     `bun:"nginx_server_access_level,notnull"`
	ExportDataAccessLevel   string     `bun:"export_data_access_level,notnull"`
	TrafficStatsAccessLevel string     `bun:"traffic_stats_access_level,notnull"`
	RateLimitsAccessLevel   string     `bun:"rate_limits_access_level,notnull"`
	StreamsAccessLevel      string     `bun:"streams_access_level,notnull"`
	LoginFailedAttempts     int        `bun:"login_failed_attempts,notnull"`
	ID                      uuid.UUID  `bun:"id,pk"`
	Enabled                 bool       `bun:"enabled,notnull"`
	TotpValidated           bool       `bun:"totp_validated,notnull"`
}

type userTokenModel struct {
	bun.BaseModel `bun:"user_token"`

	CreatedAt  time.Time  `bun:"created_at,notnull"`
	Expiration *time.Time `bun:"expiration"`
	Name       string     `bun:"name,notnull"`
	ID         uuid.UUID  `bun:"id,pk"`
	UserID     uuid.UUID  `bun:"user_id,notnull"`
}

type sessionModel struct {
	bun.BaseModel `bun:"user_session"`

	CreatedAt   time.Time `bun:"created_at,notnull"`
	ExpiresAt   time.Time `bun:"expires_at,notnull"`
	ID          uuid.UUID `bun:"id,pk"`
	IterationID uuid.UUID `bun:"iteration_id,notnull"`
	UserID      uuid.UUID `bun:"user_id,notnull"`
}
