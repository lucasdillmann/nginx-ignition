package user

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/user"
)

func toDomain(dto *userRequestDTO) *user.SaveRequest {
	if dto == nil {
		return nil
	}

	return &user.SaveRequest{
		ID:         uuid.New(),
		Enabled:    getBoolValue(dto.Enabled),
		RemoveTOTP: getBoolValue(dto.RemoveTOTP),
		Name:       getStringValue(dto.Name),
		Username:   getStringValue(dto.Username),
		Password:   dto.Password,
		Permissions: user.Permissions{
			Hosts:        user.AccessLevel(dto.Permissions.Hosts),
			Streams:      user.AccessLevel(dto.Permissions.Streams),
			Certificates: user.AccessLevel(dto.Permissions.Certificates),
			Logs:         user.AccessLevel(dto.Permissions.Logs),
			Integrations: user.AccessLevel(dto.Permissions.Integrations),
			AccessLists:  user.AccessLevel(dto.Permissions.AccessLists),
			Settings:     user.AccessLevel(dto.Permissions.Settings),
			Users:        user.AccessLevel(dto.Permissions.Users),
			NginxServer:  user.AccessLevel(dto.Permissions.NginxServer),
			ExportData:   user.AccessLevel(dto.Permissions.ExportData),
			VPNs:         user.AccessLevel(dto.Permissions.VPNs),
			Caches:       user.AccessLevel(dto.Permissions.Caches),
			TrafficStats: user.AccessLevel(dto.Permissions.TrafficStats),
			RateLimits:   user.AccessLevel(dto.Permissions.RateLimits),
		},
	}
}

func toDTO(domain *user.User) *userResponseDTO {
	if domain == nil {
		return nil
	}

	totpEnabled := false
	totpData := domain.TOTP

	if totpData.Validated && totpData.Secret != nil && strings.TrimSpace(*totpData.Secret) != "" {
		totpEnabled = true
	}

	var lock *userLockDTO
	if domain.LoginLockout.IsLocked(time.Now()) {
		lock = &userLockDTO{
			Attempts: domain.LoginLockout.FailedAttempts,
			Until:    *domain.LoginLockout.LockedUntil,
		}
	}

	return &userResponseDTO{
		ID:          domain.ID,
		Enabled:     domain.Enabled,
		TOTPEnabled: totpEnabled,
		Name:        domain.Name,
		Username:    domain.Username,
		Lock:        lock,
		Permissions: userPermissionsDTO{
			Hosts:        string(domain.Permissions.Hosts),
			Streams:      string(domain.Permissions.Streams),
			Certificates: string(domain.Permissions.Certificates),
			Logs:         string(domain.Permissions.Logs),
			Integrations: string(domain.Permissions.Integrations),
			AccessLists:  string(domain.Permissions.AccessLists),
			Settings:     string(domain.Permissions.Settings),
			Users:        string(domain.Permissions.Users),
			NginxServer:  string(domain.Permissions.NginxServer),
			ExportData:   string(domain.Permissions.ExportData),
			VPNs:         string(domain.Permissions.VPNs),
			Caches:       string(domain.Permissions.Caches),
			TrafficStats: string(domain.Permissions.TrafficStats),
			RateLimits:   string(domain.Permissions.RateLimits),
		},
	}
}

func toAPITokenDTO(domain *user.APIToken) *apiTokenResponseDTO {
	if domain == nil {
		return nil
	}

	return &apiTokenResponseDTO{
		ID:         domain.ID,
		Name:       domain.Name,
		Expiration: domain.Expiration,
		CreatedAt:  domain.CreatedAt,
	}
}

func toAPITokenCreatedDTO(domain *user.APIToken, token string) *apiTokenCreatedResponseDTO {
	if domain == nil {
		return nil
	}

	return &apiTokenCreatedResponseDTO{
		ID:         domain.ID,
		Name:       domain.Name,
		Token:      token,
		Expiration: domain.Expiration,
		CreatedAt:  domain.CreatedAt,
	}
}

func toAPITokenDomain(dto *apiTokenCreateRequestDTO) *user.NewAPITokenRequest {
	if dto == nil {
		return nil
	}

	return &user.NewAPITokenRequest{
		Name:       getStringValue(dto.Name),
		Expiration: dto.Expiration,
	}
}

func getBoolValue(value *bool) bool {
	if value == nil {
		return false
	}

	return *value
}

func getStringValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
