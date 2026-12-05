package user

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/coreerror"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pagination"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/user/passwordhash"
)

func Test_service(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		t.Run("returns user when found", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			expected := newUser()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), expected.ID).Return(expected, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.Get(t.Context(), expected.ID)

			assert.NoError(t, err)
			assert.Equal(t, expected, result)
		})

		t.Run("returns error when repository fails", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()
			expectedErr := errors.New("not found")

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), id).Return(nil, expectedErr)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.Get(t.Context(), id)

			assert.Error(t, err)
			assert.Nil(t, result)
			assert.Equal(t, expectedErr, err)
		})
	})

	t.Run("Delete", func(t *testing.T) {
		t.Run("deletes successfully", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().DeleteByID(t.Context(), id).Return(nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.Delete(t.Context(), id)

			assert.NoError(t, err)
		})
	})

	t.Run("List", func(t *testing.T) {
		t.Run("returns paginated results", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			expectedPage := pagination.Of([]User{*newUser()})
			searchTerms := "test"

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindPage(t.Context(), 10, 1, &searchTerms).Return(expectedPage, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.List(t.Context(), 10, 1, &searchTerms)

			assert.NoError(t, err)
			assert.Equal(t, expectedPage, result)
		})
	})

	t.Run("GetCount", func(t *testing.T) {
		t.Run("returns count", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			expectedCount := 5

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().Count(t.Context()).Return(expectedCount, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			count, err := svc.GetCount(t.Context())

			assert.NoError(t, err)
			assert.Equal(t, expectedCount, count)
		})
	})

	t.Run("OnboardingCompleted", func(t *testing.T) {
		t.Run("returns true when users exist", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().Count(t.Context()).Return(1, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			completed, err := svc.OnboardingCompleted(t.Context())

			assert.NoError(t, err)
			assert.True(t, completed)
		})

		t.Run("returns false when no users exist", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().Count(t.Context()).Return(0, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			completed, err := svc.OnboardingCompleted(t.Context())

			assert.NoError(t, err)
			assert.False(t, completed)
		})
	})

	t.Run("Save", func(t *testing.T) {
		t.Run("saves user successfully", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			request := newSaveRequest()
			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), request.ID).Return(nil, nil)
			repo.EXPECT().FindByUsername(t.Context(), request.Username).Return(nil, nil)
			repo.EXPECT().Save(t.Context(), gomock.Any()).Return(nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.Save(t.Context(), request, nil)

			assert.NoError(t, err)
		})

		t.Run("removes TOTP when requested", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.TOTP = TOTP{Secret: new("secret"), Validated: true}

			request := newSaveRequest()
			request.ID = usr.ID
			request.Password = nil
			request.RemoveTOTP = true

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), request.ID).Return(usr, nil)
			repo.EXPECT().FindByUsername(t.Context(), request.Username).Return(usr, nil)
			repo.EXPECT().Save(t.Context(), gomock.Any()).DoAndReturn(func(_ any, u *User) error {
				assert.Nil(t, u.TOTP.Secret)
				assert.False(t, u.TOTP.Validated)
				return nil
			})

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.Save(t.Context(), request, nil)

			assert.NoError(t, err)
		})

		t.Run("revokes the sessions when an existing user's password changes", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()

			request := newSaveRequest()
			request.ID = usr.ID
			request.Username = usr.Username
			request.Password = new("newpassword")

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), request.ID).Return(usr, nil)
			repo.EXPECT().FindByUsername(t.Context(), request.Username).Return(usr, nil)
			repo.EXPECT().
				SaveAndDeleteSessions(t.Context(), gomock.Any(), nil).
				Return(nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.Save(t.Context(), request, nil)

			assert.NoError(t, err)
		})

		t.Run("keeps the sessions when the password is not changed", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()

			request := newSaveRequest()
			request.ID = usr.ID
			request.Username = usr.Username
			request.Password = nil

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), request.ID).Return(usr, nil)
			repo.EXPECT().FindByUsername(t.Context(), request.Username).Return(usr, nil)
			repo.EXPECT().Save(t.Context(), gomock.Any()).Return(nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.Save(t.Context(), request, nil)

			assert.NoError(t, err)
		})

		t.Run(
			"preserves the login lockout when an existing user's password changes",
			func(t *testing.T) {
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()

				usr := newUser()
				lockedUntil := time.Now().Add(time.Minute)
				usr.LoginLockout = LoginLockout{FailedAttempts: 5, LockedUntil: &lockedUntil}

				request := newSaveRequest()
				request.ID = usr.ID
				request.Username = usr.Username
				request.Password = new("newpassword")

				repo := NewMockedRepository(ctrl)
				repo.EXPECT().FindByID(t.Context(), request.ID).Return(usr, nil)
				repo.EXPECT().FindByUsername(t.Context(), request.Username).Return(usr, nil)
				repo.EXPECT().
					SaveAndDeleteSessions(t.Context(), gomock.Any(), nil).
					DoAndReturn(func(_ any, u *User, _ *uuid.UUID) error {
						assert.Equal(t, usr.LoginLockout, u.LoginLockout)
						return nil
					})

				cfg := &configuration.Configuration{}
				svc, _ := newTestService(repo, cfg)
				err := svc.Save(t.Context(), request, nil)

				assert.NoError(t, err)
			},
		)
	})

	t.Run("resetPassword", func(t *testing.T) {
		t.Run("persists the new password and revokes the sessions", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByUsername(t.Context(), usr.Username).Return(usr, nil)
			repo.EXPECT().
				SaveAndDeleteSessions(t.Context(), gomock.Any(), nil).
				Return(nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			newPassword, err := svc.resetPassword(t.Context(), usr.Username)

			require.NoError(t, err)
			assert.Len(t, newPassword, 8)
		})
	})

	t.Run("FinishOnboarding", func(t *testing.T) {
		t.Run("creates the initial user successfully", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			request := newSaveRequest()
			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByUsername(t.Context(), request.Username).Return(nil, nil)
			repo.EXPECT().TryCreateInitialUser(t.Context(), gomock.Any()).Return(true, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.FinishOnboarding(t.Context(), request)

			assert.NoError(t, err)
		})

		t.Run(
			"returns ErrOnboardingAlreadyCompleted when user table is not empty",
			func(t *testing.T) {
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()

				request := newSaveRequest()
				repo := NewMockedRepository(ctrl)
				repo.EXPECT().FindByUsername(t.Context(), request.Username).Return(nil, nil)
				repo.EXPECT().TryCreateInitialUser(t.Context(), gomock.Any()).Return(false, nil)

				cfg := &configuration.Configuration{}
				svc, _ := newTestService(repo, cfg)
				err := svc.FinishOnboarding(t.Context(), request)

				assert.ErrorIs(t, err, ErrOnboardingAlreadyCompleted)
			},
		)

		t.Run("returns validation error before repository call", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			request := newSaveRequest()
			request.Password = nil

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByUsername(t.Context(), request.Username).Return(nil, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.FinishOnboarding(t.Context(), request)

			assert.Error(t, err)
		})
	})

	t.Run("Authenticate", func(t *testing.T) {
		cfg := &configuration.Configuration{}
		ph := passwordhash.New(cfg)
		password := "password"
		hash, salt, _ := ph.Hash(password)

		t.Run("returns error when user not found", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByUsername(t.Context(), "nonexistent").Return(nil, nil)

			svc, _ := newTestService(repo, cfg)
			outcome, result, err := svc.Authenticate(t.Context(), "nonexistent", "password", "")

			require.Error(t, err)
			assert.Nil(t, result)
			assert.Equal(t, outcome, AuthenticationFailed)

			var coreErr *coreerror.CoreError
			require.ErrorAs(t, err, &coreErr)
			assert.Equal(t, i18n.K.CoreUserInvalidCredentials, coreErr.Message.Key)
		})

		t.Run("returns success when password matches and TOTP disabled", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.PasswordHash = hash
			usr.PasswordSalt = salt
			usr.TOTP.Validated = false

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByUsername(t.Context(), usr.Username).Return(usr, nil)

			svc, _ := newTestService(repo, cfg)
			outcome, result, err := svc.Authenticate(t.Context(), usr.Username, password, "")

			assert.NoError(t, err)
			assert.Equal(t, usr, result)
			assert.Equal(t, AuthenticationSuccessful, outcome)
		})

		t.Run("returns failure when password does not match", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.PasswordHash = hash
			usr.PasswordSalt = salt

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByUsername(t.Context(), usr.Username).Return(usr, nil)
			repo.EXPECT().
				RecordLoginFailure(t.Context(), usr.ID, 5, gomock.Any()).
				Return(&LoginLockout{FailedAttempts: 1}, nil)

			svc, _ := newTestService(repo, cfg)
			outcome, result, err := svc.Authenticate(t.Context(), usr.Username, "wrongpassword", "")

			require.Error(t, err)
			assert.Nil(t, result)
			assert.Equal(t, outcome, AuthenticationFailed)

			var coreErr *coreerror.CoreError
			require.ErrorAs(t, err, &coreErr)
			assert.Equal(t, i18n.K.CoreUserInvalidCredentials, coreErr.Message.Key)
		})

		t.Run("returns missing TOTP when enabled but code empty", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.PasswordHash = hash
			usr.PasswordSalt = salt
			usr.TOTP = TOTP{Secret: new("JBSWY3DPEHPK3PXP"), Validated: true}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByUsername(t.Context(), usr.Username).Return(usr, nil)

			svc, _ := newTestService(repo, cfg)
			outcome, result, err := svc.Authenticate(t.Context(), usr.Username, password, "")

			assert.NoError(t, err)
			assert.Nil(t, result)
			assert.Equal(t, AuthenticationMissingTOTP, outcome)
		})

		t.Run("returns failure when TOTP enabled but code invalid", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.PasswordHash = hash
			usr.PasswordSalt = salt
			usr.TOTP = TOTP{Secret: new("JBSWY3DPEHPK3PXP"), Validated: true}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByUsername(t.Context(), usr.Username).Return(usr, nil)
			repo.EXPECT().
				RecordLoginFailure(t.Context(), usr.ID, 5, gomock.Any()).
				Return(&LoginLockout{FailedAttempts: 1}, nil)

			svc, _ := newTestService(repo, cfg)
			outcome, result, err := svc.Authenticate(t.Context(), usr.Username, password, "000000")

			assert.NoError(t, err)
			assert.Nil(t, result)
			assert.Equal(t, AuthenticationFailed, outcome)
		})

		t.Run("returns success when TOTP enabled and code valid", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			secret := "JBSWY3DPEHPK3PXP"
			code, _ := totp.GenerateCode(secret, time.Now())

			usr := newUser()
			usr.PasswordHash = hash
			usr.PasswordSalt = salt
			usr.TOTP = TOTP{Secret: &secret, Validated: true}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByUsername(t.Context(), usr.Username).Return(usr, nil)
			repo.EXPECT().TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, code).Return(true, nil)

			svc, _ := newTestService(repo, cfg)
			outcome, result, err := svc.Authenticate(t.Context(), usr.Username, password, code)

			assert.NoError(t, err)
			assert.Equal(t, usr, result)
			assert.Equal(t, AuthenticationSuccessful, outcome)
		})

		t.Run("returns failure when TOTP code is reused", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			secret := "JBSWY3DPEHPK3PXP"
			code, _ := totp.GenerateCode(secret, time.Now())

			usr := newUser()
			usr.PasswordHash = hash
			usr.PasswordSalt = salt
			usr.TOTP = TOTP{Secret: &secret, Validated: true}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByUsername(t.Context(), usr.Username).Return(usr, nil)
			repo.EXPECT().TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, code).Return(false, nil)
			repo.EXPECT().
				RecordLoginFailure(t.Context(), usr.ID, 5, gomock.Any()).
				Return(&LoginLockout{FailedAttempts: 1}, nil)

			svc, _ := newTestService(repo, cfg)
			outcome, result, err := svc.Authenticate(t.Context(), usr.Username, password, code)

			assert.NoError(t, err)
			assert.Nil(t, result)
			assert.Equal(t, AuthenticationFailed, outcome)
		})

		t.Run("checks reuse with the trimmed code", func(t *testing.T) {
			secret := "JBSWY3DPEHPK3PXP"
			code, _ := totp.GenerateCode(secret, time.Now())

			paddedCodes := []string{" " + code, code + " ", "\t" + code, "\n" + code + "\r"}

			for _, padded := range paddedCodes {
				ctrl := gomock.NewController(t)

				usr := newUser()
				usr.PasswordHash = hash
				usr.PasswordSalt = salt
				usr.TOTP = TOTP{Secret: &secret, Validated: true}

				repo := NewMockedRepository(ctrl)
				repo.EXPECT().FindByUsername(t.Context(), usr.Username).Return(usr, nil)
				repo.EXPECT().
					TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, code).
					Return(false, nil)
				repo.EXPECT().
					RecordLoginFailure(t.Context(), usr.ID, 5, gomock.Any()).
					Return(&LoginLockout{FailedAttempts: 1}, nil)

				svc, _ := newTestService(repo, cfg)
				outcome, result, err := svc.Authenticate(
					t.Context(),
					usr.Username,
					password,
					padded,
				)

				assert.NoError(t, err)
				assert.Nil(t, result)
				assert.Equal(t, AuthenticationFailed, outcome)
				ctrl.Finish()
			}
		})

		t.Run("returns invalid credentials when account is locked", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.PasswordHash = hash
			usr.PasswordSalt = salt
			lockedUntil := time.Now().Add(time.Minute)
			usr.LoginLockout = LoginLockout{FailedAttempts: 5, LockedUntil: &lockedUntil}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByUsername(t.Context(), usr.Username).Return(usr, nil)

			svc, _ := newTestService(repo, cfg)
			outcome, result, err := svc.Authenticate(t.Context(), usr.Username, password, "")

			require.Error(t, err)
			assert.Nil(t, result)
			assert.Equal(t, AuthenticationFailed, outcome)

			var coreErr *coreerror.CoreError
			require.ErrorAs(t, err, &coreErr)
			assert.Equal(t, i18n.K.CoreUserInvalidCredentials, coreErr.Message.Key)
		})

		t.Run("resets an expired lock before verifying credentials", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.PasswordHash = hash
			usr.PasswordSalt = salt
			expired := time.Now().Add(-time.Minute)
			usr.LoginLockout = LoginLockout{FailedAttempts: 5, LockedUntil: &expired}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByUsername(t.Context(), usr.Username).Return(usr, nil)
			repo.EXPECT().ClearExpiredLockout(t.Context(), usr.ID, expired).Return(true, nil)

			svc, _ := newTestService(repo, cfg)
			outcome, result, err := svc.Authenticate(t.Context(), usr.Username, password, "")

			assert.NoError(t, err)
			assert.Equal(t, usr, result)
			assert.Equal(t, AuthenticationSuccessful, outcome)
		})

		t.Run("resets the lockout after a successful login", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.PasswordHash = hash
			usr.PasswordSalt = salt
			usr.LoginLockout = LoginLockout{FailedAttempts: 3}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByUsername(t.Context(), usr.Username).Return(usr, nil)
			repo.EXPECT().ResetLoginLockout(t.Context(), usr.ID).Return(new("testuser"), nil)

			svc, _ := newTestService(repo, cfg)
			outcome, result, err := svc.Authenticate(t.Context(), usr.Username, password, "")

			assert.NoError(t, err)
			assert.Equal(t, usr, result)
			assert.Equal(t, AuthenticationSuccessful, outcome)
		})

		t.Run("does not record failures when the policy is disabled", func(t *testing.T) {
			t.Setenv("NGINX_IGNITION_SECURITY_LOGIN_POLICY_ENABLED", "false")

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.PasswordHash = hash
			usr.PasswordSalt = salt

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByUsername(t.Context(), usr.Username).Return(usr, nil)

			svc, _ := newTestService(repo, cfg)
			outcome, result, err := svc.Authenticate(t.Context(), usr.Username, "wrongpassword", "")

			require.Error(t, err)
			assert.Nil(t, result)
			assert.Equal(t, AuthenticationFailed, outcome)
		})
	})

	t.Run("Unlock", func(t *testing.T) {
		t.Run("clears the lockout", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().ResetLoginLockout(t.Context(), id).Return(new("testuser"), nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.Unlock(t.Context(), id)

			assert.NoError(t, err)
		})

		t.Run("succeeds when the user is already unlocked", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().ResetLoginLockout(t.Context(), id).Return(new("testuser"), nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.Unlock(t.Context(), id)

			assert.NoError(t, err)
		})

		t.Run("returns not found when user does not exist", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().ResetLoginLockout(t.Context(), id).Return(nil, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.Unlock(t.Context(), id)

			require.Error(t, err)

			var coreErr *coreerror.CoreError
			require.ErrorAs(t, err, &coreErr)
			assert.Equal(t, i18n.K.CoreUserNotFoundById, coreErr.Message.Key)
		})
	})

	t.Run("UpdateProfile", func(t *testing.T) {
		t.Run("updates profile successfully", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			newName := "Updated Name"
			newUsername := "updateduser"

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)
			repo.EXPECT().FindByUsername(t.Context(), newUsername).Return(usr, nil)
			repo.EXPECT().
				Save(t.Context(), gomock.Any()).
				DoAndReturn(func(_ any, updated *User) error {
					assert.Equal(t, newName, updated.Name)
					assert.Equal(t, newUsername, updated.Username)
					assert.Equal(t, usr.PasswordHash, updated.PasswordHash)
					assert.Equal(t, usr.Permissions, updated.Permissions)
					return nil
				})

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.UpdateProfile(t.Context(), usr.ID, newName, newUsername)

			assert.NoError(t, err)
		})

		t.Run("fails when username is taken", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			otherUser := newUser()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)
			repo.EXPECT().FindByUsername(t.Context(), "takenuser").Return(otherUser, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.UpdateProfile(t.Context(), usr.ID, "Updated Name", "takenuser")

			assert.Error(t, err)
		})

		t.Run("fails when name is too short", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)
			repo.EXPECT().FindByUsername(t.Context(), usr.Username).Return(usr, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.UpdateProfile(t.Context(), usr.ID, "ab", usr.Username)

			assert.Error(t, err)
		})
	})

	t.Run("GetStatus", func(t *testing.T) {
		t.Run("returns true when enabled", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().IsEnabledByID(t.Context(), id).Return(true, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			enabled, err := svc.GetStatus(t.Context(), id)

			assert.NoError(t, err)
			assert.True(t, enabled)
		})
	})

	t.Run("GetTOTPStatus", func(t *testing.T) {
		t.Run("returns true when validated and secret exists", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.TOTP = TOTP{Secret: new("JBSWY3DPEHPK3PXP"), Validated: true}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			status, err := svc.GetTOTPStatus(t.Context(), usr.ID)

			assert.NoError(t, err)
			assert.True(t, status)
		})

		t.Run("returns false when not validated", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.TOTP = TOTP{Secret: new("JBSWY3DPEHPK3PXP"), Validated: false}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			status, err := svc.GetTOTPStatus(t.Context(), usr.ID)

			assert.NoError(t, err)
			assert.False(t, status)
		})

		t.Run("returns false when secret is missing", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.TOTP = TOTP{Secret: nil, Validated: true}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			status, err := svc.GetTOTPStatus(t.Context(), usr.ID)

			assert.NoError(t, err)
			assert.False(t, status)
		})
	})

	t.Run("DisableTOTP", func(t *testing.T) {
		t.Run("disables successfully", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.TOTP = TOTP{Secret: new("JBSWY3DPEHPK3PXP"), Validated: true}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)
			repo.EXPECT().Save(t.Context(), gomock.Any()).DoAndReturn(func(_ any, u *User) error {
				assert.Nil(t, u.TOTP.Secret)
				assert.False(t, u.TOTP.Validated)
				return nil
			})

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.DisableTOTP(t.Context(), usr.ID)

			assert.NoError(t, err)
		})
	})

	t.Run("EnableTOTP", func(t *testing.T) {
		t.Run("enables and returns provisioning URL", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)
			repo.EXPECT().Save(t.Context(), gomock.Any()).DoAndReturn(func(_ any, u *User) error {
				assert.NotNil(t, u.TOTP.Secret)
				assert.False(t, u.TOTP.Validated)
				return nil
			})

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			url, err := svc.EnableTOTP(t.Context(), usr.ID)

			assert.NoError(t, err)
			assert.Contains(t, url, "otpauth://totp/nginx%20ignition")
			assert.Contains(t, url, usr.Username)
		})
	})

	t.Run("ActivateTOTP", func(t *testing.T) {
		t.Run("activates with valid code", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			// Use a fixed secret and generate a valid code for it
			secret := "JBSWY3DPEHPK3PXP"
			code, _ := totp.GenerateCode(secret, time.Now())

			usr := newUser()
			usr.TOTP = TOTP{Secret: &secret, Validated: false}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)
			repo.EXPECT().Save(t.Context(), gomock.Any()).DoAndReturn(func(_ any, u *User) error {
				assert.True(t, u.TOTP.Validated)
				return nil
			})
			repo.EXPECT().TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, code).Return(true, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			ok, err := svc.ActivateTOTP(t.Context(), usr.ID, code)

			assert.NoError(t, err)
			assert.True(t, ok)
		})

		t.Run("records the trimmed code", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			secret := "JBSWY3DPEHPK3PXP"
			code, _ := totp.GenerateCode(secret, time.Now())

			usr := newUser()
			usr.TOTP = TOTP{Secret: &secret, Validated: false}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)
			repo.EXPECT().Save(t.Context(), gomock.Any()).Return(nil)
			repo.EXPECT().TryUpdateLastUsedTOTPCode(t.Context(), usr.ID, code).Return(true, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			ok, err := svc.ActivateTOTP(t.Context(), usr.ID, " "+code+"\n")

			assert.NoError(t, err)
			assert.True(t, ok)
		})

		t.Run("returns false with invalid code", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.TOTP = TOTP{Secret: new("JBSWY3DPEHPK3PXP"), Validated: false}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			ok, err := svc.ActivateTOTP(t.Context(), usr.ID, "000000")

			assert.NoError(t, err)
			assert.False(t, ok)
		})
	})

	t.Run("ListAPITokens", func(t *testing.T) {
		t.Run("returns the user tokens", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			expected := pagination.New(0, 25, 1, []APIToken{*newAPIToken(usr)})

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)
			repo.EXPECT().
				FindTokensByUserID(t.Context(), usr.ID, 0, 25, nil).
				Return(expected, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.ListAPITokens(t.Context(), usr.ID, 25, 0, nil)

			assert.NoError(t, err)
			assert.Equal(t, expected, result)
		})

		t.Run("returns error when user is not found", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), id).Return(nil, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.ListAPITokens(t.Context(), id, 25, 0, nil)

			assert.Error(t, err)
			assert.Nil(t, result)
		})
	})

	t.Run("CreateAPIToken", func(t *testing.T) {
		t.Run("persists the new token", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			expiration := time.Now().Add(time.Hour * 24)
			request := &NewAPITokenRequest{Name: "  automation  ", Expiration: &expiration}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)
			repo.EXPECT().ExistsTokenByName(t.Context(), usr.ID, "automation").Return(false, nil)
			repo.EXPECT().CreateToken(t.Context(), gomock.Any()).DoAndReturn(
				func(_ any, token *APIToken) error {
					assert.Equal(t, usr.ID, token.UserID)
					assert.Equal(t, "automation", token.Name)
					require.NotNil(t, token.Expiration)
					assert.False(t, token.CreatedAt.IsZero())
					assert.NotEqual(t, uuid.Nil, token.ID)
					return nil
				},
			)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.CreateAPIToken(t.Context(), usr.ID, request)

			assert.NoError(t, err)
			require.NotNil(t, result)
			assert.Equal(t, usr.ID, result.UserID)
			assert.Equal(t, "automation", result.Name)
		})

		t.Run("supports tokens without expiration", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			request := &NewAPITokenRequest{Name: "no-expiration"}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)
			repo.EXPECT().ExistsTokenByName(t.Context(), usr.ID, "no-expiration").Return(false, nil)
			repo.EXPECT().CreateToken(t.Context(), gomock.Any()).Return(nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.CreateAPIToken(t.Context(), usr.ID, request)

			assert.NoError(t, err)
			require.NotNil(t, result)
			assert.Nil(t, result.Expiration)
		})

		t.Run("returns a consistency error for duplicated names", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			request := &NewAPITokenRequest{Name: "Automation"}

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)
			repo.EXPECT().ExistsTokenByName(t.Context(), usr.ID, "Automation").Return(true, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.CreateAPIToken(t.Context(), usr.ID, request)

			assert.Error(t, err)
			assert.Nil(t, result)
		})

		t.Run("returns error when repository fails", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			expectedErr := errors.New("insert failed")

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)
			repo.EXPECT().ExistsTokenByName(t.Context(), usr.ID, "token").Return(false, nil)
			repo.EXPECT().CreateToken(t.Context(), gomock.Any()).Return(expectedErr)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.CreateAPIToken(
				t.Context(),
				usr.ID,
				&NewAPITokenRequest{Name: "token"},
			)

			assert.Equal(t, expectedErr, err)
			assert.Nil(t, result)
		})
	})

	t.Run("DeleteAPIToken", func(t *testing.T) {
		t.Run("deletes the token", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			token := newAPIToken(usr)

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindTokenByID(t.Context(), usr.ID, token.ID).Return(token, nil)
			repo.EXPECT().DeleteTokenByID(t.Context(), usr.ID, token.ID).Return(nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.DeleteAPIToken(t.Context(), usr.ID, token.ID)

			assert.NoError(t, err)
		})

		t.Run("returns error when the token does not exist", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindTokenByID(t.Context(), usr.ID, gomock.Any()).Return(nil, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.DeleteAPIToken(t.Context(), usr.ID, uuid.New())

			assert.Error(t, err)
		})
	})

	t.Run("FindAPIToken", func(t *testing.T) {
		t.Run("returns the token when found", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			expected := newAPIToken(usr)

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindTokenByID(t.Context(), usr.ID, expected.ID).Return(expected, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.FindAPIToken(t.Context(), usr.ID, expected.ID)

			assert.NoError(t, err)
			assert.Equal(t, expected, result)
		})

		t.Run("returns nil when not found", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindTokenByID(t.Context(), usr.ID, gomock.Any()).Return(nil, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.FindAPIToken(t.Context(), usr.ID, uuid.New())

			assert.NoError(t, err)
			assert.Nil(t, result)
		})
	})

	t.Run("UpdatePassword", func(t *testing.T) {
		cfg := &configuration.Configuration{}
		ph := passwordhash.New(cfg)
		password := "password"
		hash, salt, _ := ph.Hash(password)

		t.Run("persists the new password and deletes the other sessions", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.PasswordHash = hash
			usr.PasswordSalt = salt
			currentSessionID := uuid.New()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)
			repo.EXPECT().
				SaveAndDeleteSessions(t.Context(), gomock.Any(), &currentSessionID).
				Return(nil)

			svc, _ := newTestService(repo, cfg)
			err := svc.UpdatePassword(
				t.Context(),
				usr.ID,
				currentSessionID,
				password,
				"newpassword",
			)

			assert.NoError(t, err)
		})

		t.Run("returns error when the current password does not match", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			usr.PasswordHash = hash
			usr.PasswordSalt = salt

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindByID(t.Context(), usr.ID).Return(usr, nil)

			svc, _ := newTestService(repo, cfg)
			err := svc.UpdatePassword(
				t.Context(),
				usr.ID,
				uuid.New(),
				"wrongpassword",
				"newpassword",
			)

			assert.Error(t, err)
		})
	})

	t.Run("StartSession", func(t *testing.T) {
		t.Run("persists the new session", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			expiresAt := time.Now().Add(time.Hour)

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().SaveSession(t.Context(), gomock.Any()).Return(nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.StartSession(t.Context(), usr.ID, expiresAt)

			require.NoError(t, err)
			require.NotNil(t, result)
			assert.NotEqual(t, uuid.Nil, result.ID)
			assert.NotEqual(t, uuid.Nil, result.IterationID)
			assert.Equal(t, usr.ID, result.UserID)
			assert.Equal(t, expiresAt, result.ExpiresAt)
		})

		t.Run("returns error when repository fails", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			expectedErr := errors.New("failure")

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().SaveSession(t.Context(), gomock.Any()).Return(expectedErr)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.StartSession(t.Context(), uuid.New(), time.Now().Add(time.Hour))

			assert.Error(t, err)
			assert.Nil(t, result)
			assert.Equal(t, expectedErr, err)
		})

		t.Run("returns error when the expiration is not in the future", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := NewMockedRepository(ctrl)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.StartSession(t.Context(), uuid.New(), time.Now())

			assert.Error(t, err)
			assert.Nil(t, result)
		})
	})

	t.Run("FindSession", func(t *testing.T) {
		t.Run("returns the session when found", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			expected := newSession(usr)

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindSession(t.Context(), expected.ID).Return(expected, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.FindSession(t.Context(), expected.ID)

			assert.NoError(t, err)
			assert.Equal(t, expected, result)
		})

		t.Run("returns nil when not found", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().FindSession(t.Context(), id).Return(nil, nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.FindSession(t.Context(), id)

			assert.NoError(t, err)
			assert.Nil(t, result)
		})
	})

	t.Run("StopSession", func(t *testing.T) {
		t.Run("deletes the session", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().DeleteSession(t.Context(), id).Return(nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.StopSession(t.Context(), id)

			assert.NoError(t, err)
		})
	})

	t.Run("RotateSession", func(t *testing.T) {
		t.Run("updates the session with a new iteration", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			usr := newUser()
			sessionID := uuid.New()
			currentIterationID := uuid.New()
			expiresAt := time.Now().Add(time.Hour)

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().
				RotateSession(t.Context(), gomock.Any(), currentIterationID).
				Return(nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.RotateSession(
				t.Context(),
				sessionID,
				usr.ID,
				currentIterationID,
				expiresAt,
			)

			require.NoError(t, err)
			require.NotNil(t, result)
			assert.Equal(t, sessionID, result.ID)
			assert.NotEqual(t, currentIterationID, result.IterationID)
			assert.Equal(t, usr.ID, result.UserID)
			assert.Equal(t, expiresAt, result.ExpiresAt)
		})

		t.Run("returns error when repository fails", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			expectedErr := errors.New("failure")

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().
				RotateSession(t.Context(), gomock.Any(), gomock.Any()).
				Return(expectedErr)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.RotateSession(
				t.Context(),
				uuid.New(),
				uuid.New(),
				uuid.New(),
				time.Now().Add(time.Hour),
			)

			assert.Error(t, err)
			assert.Nil(t, result)
			assert.Equal(t, expectedErr, err)
		})

		t.Run("returns error when the expiration is not in the future", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := NewMockedRepository(ctrl)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			result, err := svc.RotateSession(
				t.Context(),
				uuid.New(),
				uuid.New(),
				uuid.New(),
				time.Now(),
			)

			assert.Error(t, err)
			assert.Nil(t, result)
		})
	})

	t.Run("deleteExpiredSessions", func(t *testing.T) {
		t.Run("deletes the expired sessions", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := NewMockedRepository(ctrl)
			repo.EXPECT().DeleteExpiredSessions(t.Context()).Return(nil)

			cfg := &configuration.Configuration{}
			svc, _ := newTestService(repo, cfg)
			err := svc.deleteExpiredSessions(t.Context())

			assert.NoError(t, err)
		})
	})
}
