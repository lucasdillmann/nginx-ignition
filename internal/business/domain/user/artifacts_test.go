package user

import (
	"time"

	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
)

func newTestService(repo Repository, cfg *configuration.Configuration) (*service, Commands) {
	policy, err := newLoginPolicy(cfg)
	if err != nil {
		panic(err)
	}

	serviceInstance, commands := newCommands(repo, cfg, policy)
	return serviceInstance, commands
}

func newUser() *User {
	return &User{
		ID:       uuid.New(),
		Username: "testuser",
		Name:     "Test User",
		Enabled:  true,
		Permissions: Permissions{
			Hosts:        NoAccessAccessLevel,
			Streams:      NoAccessAccessLevel,
			Certificates: NoAccessAccessLevel,
			Logs:         NoAccessAccessLevel,
			Integrations: NoAccessAccessLevel,
			AccessLists:  NoAccessAccessLevel,
			Settings:     NoAccessAccessLevel,
			Users:        NoAccessAccessLevel,
			NginxServer:  ReadOnlyAccessLevel,
			ExportData:   NoAccessAccessLevel,
			VPNs:         NoAccessAccessLevel,
			Caches:       NoAccessAccessLevel,
			TrafficStats: NoAccessAccessLevel,
			RateLimits:   NoAccessAccessLevel,
		},
	}
}

func newSaveRequest() *SaveRequest {
	return &SaveRequest{
		ID:         uuid.New(),
		Username:   "testuser",
		Name:       "Test User",
		Enabled:    true,
		Password:   new("password123"),
		RemoveTOTP: false,
		Permissions: Permissions{
			Hosts:        NoAccessAccessLevel,
			Streams:      NoAccessAccessLevel,
			Certificates: NoAccessAccessLevel,
			Logs:         NoAccessAccessLevel,
			Integrations: NoAccessAccessLevel,
			AccessLists:  NoAccessAccessLevel,
			Settings:     NoAccessAccessLevel,
			Users:        NoAccessAccessLevel,
			NginxServer:  ReadOnlyAccessLevel,
			ExportData:   NoAccessAccessLevel,
			VPNs:         NoAccessAccessLevel,
			Caches:       NoAccessAccessLevel,
			TrafficStats: NoAccessAccessLevel,
			RateLimits:   NoAccessAccessLevel,
		},
	}
}

func newSession(usr *User) *Session {
	createdAt := time.Now().UTC().Truncate(time.Second)

	return &Session{
		ID:          uuid.New(),
		IterationID: uuid.New(),
		UserID:      usr.ID,
		CreatedAt:   createdAt,
		ExpiresAt:   createdAt.Add(time.Hour),
	}
}

func newAPIToken(usr *User) *APIToken {
	createdAt := time.Now().UTC().Truncate(time.Second)
	expiration := createdAt.Add(time.Hour * 24)

	return &APIToken{
		ID:         uuid.New(),
		UserID:     usr.ID,
		Name:       "test-token-" + uuid.New().String(),
		Expiration: &expiration,
		CreatedAt:  createdAt,
	}
}
