package user

import (
	"time"

	"github.com/google/uuid"
)

type userLoginRequestDTO struct {
	Username *string `json:"username"`
	Password *string `json:"password"`
	TOTP     *string `json:"totp"`
}

type userLoginResponseDTO struct {
	Token string `json:"token"`
}

type userOnboardingStatusResponseDTO struct {
	Finished bool `json:"finished"`
}

type userPasswordUpdateRequestDTO struct {
	CurrentPassword *string `json:"currentPassword"`
	NewPassword     *string `json:"newPassword"`
}

type userProfileUpdateRequestDTO struct {
	Name     *string `json:"name"`
	Username *string `json:"username"`
}

type userRequestDTO struct {
	Enabled     *bool              `json:"enabled"`
	RemoveTOTP  *bool              `json:"removeTotp"`
	Name        *string            `json:"name"`
	Username    *string            `json:"username"`
	Password    *string            `json:"password,omitempty"`
	Permissions userPermissionsDTO `json:"permissions"`
}

type userResponseDTO struct {
	Lock        *userLockDTO       `json:"lock"`
	Permissions userPermissionsDTO `json:"permissions"`
	Name        string             `json:"name"`
	Username    string             `json:"username"`
	ID          uuid.UUID          `json:"id"`
	Enabled     bool               `json:"enabled"`
	TOTPEnabled bool               `json:"totpEnabled"`
}

type userLockDTO struct {
	Until    time.Time `json:"until"`
	Attempts int       `json:"attempts"`
}

type userPermissionsDTO struct {
	Hosts        string `json:"hosts"`
	Streams      string `json:"streams"`
	Certificates string `json:"certificates"`
	Logs         string `json:"logs"`
	Integrations string `json:"integrations"`
	AccessLists  string `json:"accessLists"`
	Settings     string `json:"settings"`
	Users        string `json:"users"`
	NginxServer  string `json:"nginxServer"`
	ExportData   string `json:"exportData"`
	VPNs         string `json:"vpns"`
	Caches       string `json:"caches"`
	TrafficStats string `json:"trafficStats"`
	RateLimits   string `json:"rateLimits"`
}

type totpStatusResponseDTO struct {
	Enabled bool `json:"enabled"`
}

type totpEnableResponseDTO struct {
	URL string `json:"url"`
}

type totpActivateRequestDTO struct {
	Code *string `json:"code"`
}

type apiTokenCreateRequestDTO struct {
	Name       *string    `json:"name"`
	Expiration *time.Time `json:"expiration"`
}

type apiTokenResponseDTO struct {
	CreatedAt  time.Time  `json:"createdAt"`
	Expiration *time.Time `json:"expiration"`
	Name       string     `json:"name"`
	ID         uuid.UUID  `json:"id"`
}

type apiTokenCreatedResponseDTO struct {
	CreatedAt  time.Time  `json:"createdAt"`
	Expiration *time.Time `json:"expiration"`
	Name       string     `json:"name"`
	Token      string     `json:"token"`
	ID         uuid.UUID  `json:"id"`
}
