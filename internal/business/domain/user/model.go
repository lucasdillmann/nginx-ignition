package user

import (
	"time"

	"github.com/google/uuid"
)

type SaveRequest struct {
	Password    *string
	Permissions Permissions
	Name        string
	Username    string
	ID          uuid.UUID
	Enabled     bool
	RemoveTOTP  bool
}

type AccessLevel string

const (
	NoAccessAccessLevel  AccessLevel = "NO_ACCESS"
	ReadOnlyAccessLevel  AccessLevel = "READ_ONLY"
	ReadWriteAccessLevel AccessLevel = "READ_WRITE"
)

type User struct {
	LoginLockout LoginLockout
	Permissions  Permissions
	Name         string
	Username     string
	PasswordHash string
	PasswordSalt string
	TOTP         TOTP
	ID           uuid.UUID
	Enabled      bool
}

type LoginLockout struct {
	LockedUntil    *time.Time
	FailedAttempts int
}

func (l LoginLockout) IsLocked(now time.Time) bool {
	return l.LockedUntil != nil && now.Before(*l.LockedUntil)
}

func (l LoginLockout) IsEmpty() bool {
	return l.FailedAttempts == 0 && l.LockedUntil == nil
}

type TOTP struct {
	Secret        *string
	LastUsedCodes []string
	Validated     bool
}

type APIToken struct {
	CreatedAt  time.Time
	Expiration *time.Time
	Name       string
	ID         uuid.UUID
	UserID     uuid.UUID
}

type Session struct {
	CreatedAt   time.Time
	ExpiresAt   time.Time
	ID          uuid.UUID
	IterationID uuid.UUID
	UserID      uuid.UUID
}

type NewAPITokenRequest struct {
	Expiration *time.Time
	Name       string
}

type Permissions struct {
	Hosts        AccessLevel
	Streams      AccessLevel
	Certificates AccessLevel
	Logs         AccessLevel
	Integrations AccessLevel
	AccessLists  AccessLevel
	Settings     AccessLevel
	Users        AccessLevel
	NginxServer  AccessLevel
	ExportData   AccessLevel
	VPNs         AccessLevel
	Caches       AccessLevel
	TrafficStats AccessLevel
	RateLimits   AccessLevel
}

type AuthenticationOutcome string

const (
	AuthenticationSuccessful  AuthenticationOutcome = "SUCCESS"
	AuthenticationFailed      AuthenticationOutcome = "FAILURE"
	AuthenticationMissingTOTP AuthenticationOutcome = "MISSING_TOTP"
)
