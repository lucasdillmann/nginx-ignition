package user

import (
	"strings"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/user"
)

func toDomain(model *userModel) user.User {
	return user.User{
		ID:           model.ID,
		Enabled:      model.Enabled,
		Name:         model.Name,
		Username:     model.Username,
		PasswordHash: model.PasswordHash,
		PasswordSalt: model.PasswordSalt,
		Permissions: user.Permissions{
			Hosts:        user.AccessLevel(model.HostsAccessLevel),
			Streams:      user.AccessLevel(model.StreamsAccessLevel),
			Certificates: user.AccessLevel(model.CertificatesAccessLevel),
			Logs:         user.AccessLevel(model.LogsAccessLevel),
			Integrations: user.AccessLevel(model.IntegrationsAccessLevel),
			AccessLists:  user.AccessLevel(model.AccessListsAccessLevel),
			Settings:     user.AccessLevel(model.SettingsAccessLevel),
			Users:        user.AccessLevel(model.UsersAccessLevel),
			NginxServer:  user.AccessLevel(model.NginxServerAccessLevel),
			ExportData:   user.AccessLevel(model.ExportDataAccessLevel),
			VPNs:         user.AccessLevel(model.VPNsAccessLevel),
			Caches:       user.AccessLevel(model.CachesAccessLevel),
			TrafficStats: user.AccessLevel(model.TrafficStatsAccessLevel),
			RateLimits:   user.AccessLevel(model.RateLimitsAccessLevel),
		},
		TOTP: user.TOTP{
			Secret:        model.TotpSecret,
			Validated:     model.TotpValidated,
			LastUsedCodes: mapCodes(model.TotpLastUsedCodes),
		},
		LoginLockout: user.LoginLockout{
			FailedAttempts: model.LoginFailedAttempts,
			LockedUntil:    model.LockedUntil,
		},
	}
}

func toModel(domain *user.User) userModel {
	var totpSecret *string
	if domain.TOTP.Secret != nil && strings.TrimSpace(*domain.TOTP.Secret) != "" {
		totpSecret = domain.TOTP.Secret
	}

	return userModel{
		ID:                      domain.ID,
		Enabled:                 domain.Enabled,
		Name:                    domain.Name,
		Username:                domain.Username,
		PasswordHash:            domain.PasswordHash,
		PasswordSalt:            domain.PasswordSalt,
		HostsAccessLevel:        string(domain.Permissions.Hosts),
		StreamsAccessLevel:      string(domain.Permissions.Streams),
		CertificatesAccessLevel: string(domain.Permissions.Certificates),
		LogsAccessLevel:         string(domain.Permissions.Logs),
		IntegrationsAccessLevel: string(domain.Permissions.Integrations),
		AccessListsAccessLevel:  string(domain.Permissions.AccessLists),
		SettingsAccessLevel:     string(domain.Permissions.Settings),
		UsersAccessLevel:        string(domain.Permissions.Users),
		NginxServerAccessLevel:  string(domain.Permissions.NginxServer),
		ExportDataAccessLevel:   string(domain.Permissions.ExportData),
		VPNsAccessLevel:         string(domain.Permissions.VPNs),
		CachesAccessLevel:       string(domain.Permissions.Caches),
		TrafficStatsAccessLevel: string(domain.Permissions.TrafficStats),
		RateLimitsAccessLevel:   string(domain.Permissions.RateLimits),
		TotpSecret:              totpSecret,
		TotpValidated:           domain.TOTP.Validated,
		TotpLastUsedCodes:       mapCodesToString(domain.TOTP.LastUsedCodes),
		LoginFailedAttempts:     domain.LoginLockout.FailedAttempts,
		LockedUntil:             domain.LoginLockout.LockedUntil,
	}
}

func toAPITokenDomain(model *userTokenModel) user.APIToken {
	return user.APIToken{
		ID:         model.ID,
		UserID:     model.UserID,
		Name:       model.Name,
		Expiration: model.Expiration,
		CreatedAt:  model.CreatedAt,
	}
}

func toAPITokenModel(domain *user.APIToken) userTokenModel {
	return userTokenModel{
		ID:         domain.ID,
		UserID:     domain.UserID,
		Name:       domain.Name,
		Expiration: domain.Expiration,
		CreatedAt:  domain.CreatedAt,
	}
}

func toSessionDomain(model *sessionModel) user.Session {
	return user.Session{
		ID:          model.ID,
		IterationID: model.IterationID,
		UserID:      model.UserID,
		CreatedAt:   model.CreatedAt,
		ExpiresAt:   model.ExpiresAt,
	}
}

func toSessionModel(domain *user.Session) sessionModel {
	return sessionModel{
		ID:          domain.ID,
		IterationID: domain.IterationID,
		UserID:      domain.UserID,
		CreatedAt:   domain.CreatedAt,
		ExpiresAt:   domain.ExpiresAt,
	}
}

func mapCodes(codes *string) []string {
	if codes == nil || strings.TrimSpace(*codes) == "" {
		return nil
	}

	return strings.Split(*codes, ",")
}

func mapCodesToString(codes []string) *string {
	if len(codes) == 0 {
		return nil
	}

	result := strings.Join(codes, ",")
	return &result
}
