package user

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/coreerror"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/log"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pagination"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/validation"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/user/passwordhash"
)

type service struct {
	repository    Repository
	configuration *configuration.Configuration
	loginPolicy   *loginPolicy
}

func newService(
	repository Repository,
	cfg *configuration.Configuration,
	policy *loginPolicy,
) *service {
	return &service{
		repository:    repository,
		configuration: cfg,
		loginPolicy:   policy,
	}
}

func (s *service) Authenticate(
	ctx context.Context,
	username, password, code string,
) (AuthenticationOutcome, *User, error) {
	usr, err := s.repository.FindByUsername(ctx, username)
	if err != nil {
		return AuthenticationFailed, nil, err
	}

	if usr == nil {
		return AuthenticationFailed, nil, coreerror.New(
			i18n.M(ctx, i18n.K.CoreUserInvalidCredentials),
			true,
		)
	}

	now := time.Now()

	if s.loginPolicy.enabled && usr.LoginLockout.IsLocked(now) {
		log.Warnf(
			"Login attempt for user %q rejected: account is locked until %s",
			usr.Username,
			usr.LoginLockout.LockedUntil.Format(time.RFC3339),
		)

		return AuthenticationFailed, nil, coreerror.New(
			i18n.M(ctx, i18n.K.CoreUserInvalidCredentials),
			true,
		)
	}

	if s.loginPolicy.enabled && usr.LoginLockout.LockedUntil != nil {
		cleared, resetErr := s.repository.ClearExpiredLockout(
			ctx,
			usr.ID,
			*usr.LoginLockout.LockedUntil,
		)
		if resetErr != nil {
			return AuthenticationFailed, nil, resetErr
		}

		if !cleared {
			return AuthenticationFailed, nil, coreerror.New(
				i18n.M(ctx, i18n.K.CoreUserInvalidCredentials),
				true,
			)
		}

		usr.LoginLockout = LoginLockout{}
		log.Infof("Lockout for user %q expired; failed login attempts reset", usr.Username)
	}

	passwordMatches, err := passwordhash.New(s.configuration).
		Verify(password, usr.PasswordHash, usr.PasswordSalt)
	if err != nil {
		return AuthenticationFailed, nil, err
	}

	if !passwordMatches {
		err = s.registerLoginFailure(ctx, usr, now, "invalid password")
		if err != nil {
			return AuthenticationFailed, nil, err
		}

		return AuthenticationFailed, nil, coreerror.New(
			i18n.M(ctx, i18n.K.CoreUserInvalidCredentials),
			true,
		)
	}

	outcome, err := s.authenticateTOTP(ctx, usr, code, now)
	if err != nil {
		return AuthenticationFailed, nil, err
	}

	if outcome != AuthenticationSuccessful {
		return outcome, nil, nil
	}

	if !usr.LoginLockout.IsEmpty() {
		_, err = s.repository.ResetLoginLockout(ctx, usr.ID)
		if err != nil {
			return AuthenticationFailed, nil, err
		}

		usr.LoginLockout = LoginLockout{}
		log.Infof("User %q authenticated successfully; failed login attempts reset", usr.Username)
	}

	return AuthenticationSuccessful, usr, nil
}

func (s *service) authenticateTOTP(
	ctx context.Context,
	usr *User,
	code string,
	now time.Time,
) (AuthenticationOutcome, error) {
	totpData := usr.TOTP
	if !totpData.Validated || totpData.Secret == nil || strings.TrimSpace(*totpData.Secret) == "" {
		return AuthenticationSuccessful, nil
	}

	code = strings.TrimSpace(code)
	if code == "" {
		return AuthenticationMissingTOTP, nil
	}

	if !totp.Validate(code, *totpData.Secret) {
		err := s.registerLoginFailure(ctx, usr, now, "invalid two-factor code")
		if err != nil {
			return AuthenticationFailed, err
		}

		return AuthenticationFailed, nil
	}

	updated, err := s.repository.TryUpdateLastUsedTOTPCode(ctx, usr.ID, code)
	if err != nil {
		return AuthenticationFailed, err
	}

	if !updated {
		err = s.registerLoginFailure(ctx, usr, now, "reused two-factor code")
		if err != nil {
			return AuthenticationFailed, err
		}

		return AuthenticationFailed, nil
	}

	usr.TOTP.LastUsedCodes = append([]string{code}, usr.TOTP.LastUsedCodes...)
	if len(usr.TOTP.LastUsedCodes) > 3 {
		usr.TOTP.LastUsedCodes = usr.TOTP.LastUsedCodes[:3]
	}

	return AuthenticationSuccessful, nil
}

func (s *service) registerLoginFailure(
	ctx context.Context,
	usr *User,
	now time.Time,
	reason string,
) error {
	if !s.loginPolicy.enabled {
		return nil
	}

	lockout, err := s.repository.RecordLoginFailure(
		ctx,
		usr.ID,
		s.loginPolicy.maxConsecutiveFailures,
		now.Add(time.Duration(s.loginPolicy.lockSeconds)*time.Second),
	)
	if err != nil {
		return err
	}

	if lockout == nil {
		return nil
	}

	usr.LoginLockout = *lockout

	if lockout.LockedUntil != nil {
		log.Warnf(
			"User %q reached the maximum of %d consecutive failed login attempts and is locked until %s",
			usr.Username,
			s.loginPolicy.maxConsecutiveFailures,
			lockout.LockedUntil.Format(time.RFC3339),
		)

		return nil
	}

	log.Warnf(
		"Failed login attempt for user %q (%s): %d of %d attempts used",
		usr.Username,
		reason,
		lockout.FailedAttempts,
		s.loginPolicy.maxConsecutiveFailures,
	)

	return nil
}

func (s *service) UpdatePassword(
	ctx context.Context,
	id, currentSessionID uuid.UUID,
	currentPassword, newPassword string,
) error {
	hash := passwordhash.New(s.configuration)
	databaseState, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if databaseState == nil {
		return coreerror.New(i18n.M(ctx, i18n.K.CoreUserNotFoundById), true)
	}

	passwordMatches, err := hash.Verify(
		currentPassword,
		databaseState.PasswordHash,
		databaseState.PasswordSalt,
	)
	if err != nil {
		return err
	}

	if !passwordMatches {
		return validation.SingleFieldError(
			"currentPassword",
			i18n.M(ctx, i18n.K.CoreUserCurrentPasswordMismatch),
		)
	}

	if len(newPassword) < minimumPasswordLength {
		return validation.SingleFieldError(
			"newPassword",
			i18n.M(ctx, i18n.K.CoreUserTooShort).V("min", minimumPasswordLength),
		)
	}

	updatedHash, updatedSalt, err := hash.Hash(newPassword)
	if err != nil {
		return err
	}

	databaseState.PasswordHash = updatedHash
	databaseState.PasswordSalt = updatedSalt
	return s.repository.SaveAndDeleteSessions(ctx, databaseState, &currentSessionID)
}

func (s *service) UpdateProfile(
	ctx context.Context,
	id uuid.UUID,
	name, username string,
) error {
	databaseState, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if databaseState == nil {
		return coreerror.New(i18n.M(ctx, i18n.K.CoreUserNotFoundById), true)
	}

	request := &SaveRequest{
		ID:          id,
		Name:        name,
		Username:    username,
		Enabled:     databaseState.Enabled,
		Permissions: databaseState.Permissions,
	}

	updatedState := &User{
		ID:           id,
		Name:         name,
		Username:     username,
		Enabled:      databaseState.Enabled,
		PasswordHash: databaseState.PasswordHash,
		PasswordSalt: databaseState.PasswordSalt,
		Permissions:  databaseState.Permissions,
		TOTP:         databaseState.TOTP,
		LoginLockout: databaseState.LoginLockout,
	}

	if err := newValidator(s.repository).validate(
		ctx,
		updatedState,
		databaseState,
		request,
		&id,
	); err != nil {
		return err
	}

	return s.repository.Save(ctx, updatedState)
}

func (s *service) Get(ctx context.Context, id uuid.UUID) (*User, error) {
	return s.repository.FindByID(ctx, id)
}

func (s *service) Unlock(ctx context.Context, id uuid.UUID) error {
	username, err := s.repository.ResetLoginLockout(ctx, id)
	if err != nil {
		return err
	}

	if username == nil {
		return coreerror.New(i18n.M(ctx, i18n.K.CoreUserNotFoundById), true)
	}

	log.Infof("User %q was unlocked by an administrator", *username)

	return nil
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repository.DeleteByID(ctx, id)
}

func (s *service) GetCount(ctx context.Context) (int, error) {
	return s.repository.Count(ctx)
}

func (s *service) OnboardingCompleted(ctx context.Context) (bool, error) {
	count, err := s.repository.Count(ctx)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (s *service) Save(ctx context.Context, request *SaveRequest, currentUserID *uuid.UUID) error {
	var passwordHash, passwordSalt string
	var databaseState *User
	var err error

	databaseState, err = s.repository.FindByID(ctx, request.ID)
	if err != nil {
		return err
	}

	var totpValue TOTP
	var loginLockout LoginLockout
	if request.Password == nil && databaseState != nil {
		passwordHash = databaseState.PasswordHash
		passwordSalt = databaseState.PasswordSalt
		totpValue = databaseState.TOTP
	} else if request.Password != nil {
		passwordHash, passwordSalt, err = passwordhash.New(s.configuration).Hash(*request.Password)
		if err != nil {
			return err
		}
	}

	if databaseState != nil {
		loginLockout = databaseState.LoginLockout
	}

	if request.RemoveTOTP {
		totpValue.Secret = nil
		totpValue.Validated = false
	}

	updatedState := &User{
		ID:           request.ID,
		Enabled:      request.Enabled,
		Name:         request.Name,
		Username:     request.Username,
		PasswordHash: passwordHash,
		PasswordSalt: passwordSalt,
		Permissions:  request.Permissions,
		TOTP:         totpValue,
		LoginLockout: loginLockout,
	}

	if err := newValidator(s.repository).validate(
		ctx,
		updatedState,
		databaseState,
		request,
		currentUserID,
	); err != nil {
		return err
	}

	if request.Password != nil && databaseState != nil {
		return s.repository.SaveAndDeleteSessions(ctx, updatedState, nil)
	}

	return s.repository.Save(ctx, updatedState)
}

func (s *service) FinishOnboarding(ctx context.Context, request *SaveRequest) error {
	updatedState := &User{
		ID:          request.ID,
		Enabled:     request.Enabled,
		Name:        request.Name,
		Username:    request.Username,
		Permissions: request.Permissions,
		TOTP:        TOTP{},
	}

	if err := newValidator(s.repository).validate(
		ctx,
		updatedState,
		nil,
		request,
		nil,
	); err != nil {
		return err
	}

	var err error
	updatedState.PasswordHash, updatedState.PasswordSalt, err = passwordhash.New(s.configuration).
		Hash(*request.Password)
	if err != nil {
		return err
	}

	created, err := s.repository.TryCreateInitialUser(ctx, updatedState)
	if err != nil {
		return err
	}

	if !created {
		return ErrOnboardingAlreadyCompleted
	}

	return nil
}

func (s *service) GetStatus(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.repository.IsEnabledByID(ctx, id)
}

func (s *service) List(
	ctx context.Context,
	pageSize, pageNumber int,
	searchTerms *string,
) (*pagination.Page[User], error) {
	return s.repository.FindPage(ctx, pageSize, pageNumber, searchTerms)
}

func (s *service) GetTOTPStatus(ctx context.Context, id uuid.UUID) (bool, error) {
	usr, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return false, err
	}

	if usr == nil {
		return false, coreerror.New(i18n.M(ctx, i18n.K.CoreUserNotFoundById), true)
	}

	return usr.TOTP.Validated && usr.TOTP.Secret != nil && *usr.TOTP.Secret != "", nil
}

func (s *service) DisableTOTP(ctx context.Context, id uuid.UUID) error {
	usr, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if usr == nil {
		return coreerror.New(i18n.M(ctx, i18n.K.CoreUserNotFoundById), true)
	}

	usr.TOTP.Secret = nil
	usr.TOTP.Validated = false
	return s.repository.Save(ctx, usr)
}

func (s *service) EnableTOTP(ctx context.Context, id uuid.UUID) (string, error) {
	usr, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return "", err
	}

	if usr == nil {
		return "", coreerror.New(i18n.M(ctx, i18n.K.CoreUserNotFoundById), true)
	}

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "nginx ignition",
		AccountName: usr.Username,
	})
	if err != nil {
		return "", err
	}

	usr.TOTP.Secret = new(key.Secret())
	usr.TOTP.Validated = false

	err = s.repository.Save(ctx, usr)
	if err != nil {
		return "", err
	}

	return key.URL(), nil
}

func (s *service) ActivateTOTP(ctx context.Context, id uuid.UUID, code string) (bool, error) {
	usr, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return false, err
	}

	if usr == nil {
		return false, coreerror.New(i18n.M(ctx, i18n.K.CoreUserNotFoundById), true)
	}

	if usr.TOTP.Secret == nil || strings.TrimSpace(*usr.TOTP.Secret) == "" {
		return false, coreerror.New(i18n.M(ctx, i18n.K.CoreUserTotpNotEnabled), true)
	}

	code = strings.TrimSpace(code)
	valid := totp.Validate(code, *usr.TOTP.Secret)
	if !valid {
		return false, nil
	}

	usr.TOTP.Validated = true
	if err := s.repository.Save(ctx, usr); err != nil {
		return false, err
	}

	_, _ = s.repository.TryUpdateLastUsedTOTPCode(ctx, usr.ID, code)
	return true, nil
}

func (s *service) resetPassword(ctx context.Context, username string) (string, error) {
	user, err := s.repository.FindByUsername(ctx, username)
	if err != nil {
		return "", err
	}

	if user == nil {
		return "", coreerror.New(i18n.M(ctx, i18n.K.CoreUserNotFound), true)
	}

	newPassword := uuid.NewString()[:8]
	updatedHash, updatedSalt, err := passwordhash.New(s.configuration).Hash(newPassword)
	if err != nil {
		return "", err
	}

	user.PasswordHash = updatedHash
	user.PasswordSalt = updatedSalt
	return newPassword, s.repository.SaveAndDeleteSessions(ctx, user, nil)
}

func (s *service) ListAPITokens(
	ctx context.Context,
	id uuid.UUID,
	pageSize, pageNumber int,
	searchTerms *string,
) (*pagination.Page[APIToken], error) {
	usr, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if usr == nil {
		return nil, coreerror.New(i18n.M(ctx, i18n.K.CoreUserNotFoundById), true)
	}

	return s.repository.FindTokensByUserID(ctx, usr.ID, pageNumber, pageSize, searchTerms)
}

func (s *service) CreateAPIToken(
	ctx context.Context,
	id uuid.UUID,
	request *NewAPITokenRequest,
) (*APIToken, error) {
	usr, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if usr == nil {
		return nil, coreerror.New(i18n.M(ctx, i18n.K.CoreUserNotFoundById), true)
	}

	if err := newValidator(s.repository).validateAPIToken(ctx, usr.ID, request); err != nil {
		return nil, err
	}

	token := &APIToken{
		ID:         uuid.New(),
		UserID:     usr.ID,
		Name:       strings.TrimSpace(request.Name),
		Expiration: request.Expiration,
		CreatedAt:  time.Now(),
	}

	if err := s.repository.CreateToken(ctx, token); err != nil {
		return nil, err
	}

	return token, nil
}

func (s *service) DeleteAPIToken(ctx context.Context, id, tokenID uuid.UUID) error {
	token, err := s.repository.FindTokenByID(ctx, id, tokenID)
	if err != nil {
		return err
	}

	if token == nil {
		return coreerror.New(i18n.M(ctx, i18n.K.CoreUserTokenNotFound), true)
	}

	return s.repository.DeleteTokenByID(ctx, id, token.ID)
}

func (s *service) FindAPIToken(
	ctx context.Context,
	id, tokenID uuid.UUID,
) (*APIToken, error) {
	return s.repository.FindTokenByID(ctx, id, tokenID)
}

func (s *service) StartSession(
	ctx context.Context,
	userID uuid.UUID,
	expiresAt time.Time,
) (*Session, error) {
	if err := validateSessionExpiration(ctx, expiresAt); err != nil {
		return nil, err
	}

	session := &Session{
		ID:          uuid.New(),
		IterationID: uuid.New(),
		UserID:      userID,
		CreatedAt:   time.Now(),
		ExpiresAt:   expiresAt,
	}

	if err := s.repository.SaveSession(ctx, session); err != nil {
		return nil, err
	}

	return session, nil
}

func (s *service) FindSession(ctx context.Context, id uuid.UUID) (*Session, error) {
	return s.repository.FindSession(ctx, id)
}

func (s *service) StopSession(ctx context.Context, id uuid.UUID) error {
	return s.repository.DeleteSession(ctx, id)
}

func (s *service) RotateSession(
	ctx context.Context,
	sessionID, userID, currentIterationID uuid.UUID,
	expiresAt time.Time,
) (*Session, error) {
	if err := validateSessionExpiration(ctx, expiresAt); err != nil {
		return nil, err
	}

	session := &Session{
		ID:          sessionID,
		IterationID: uuid.New(),
		UserID:      userID,
		ExpiresAt:   expiresAt,
	}

	if err := s.repository.RotateSession(ctx, session, currentIterationID); err != nil {
		return nil, err
	}

	return session, nil
}

func (s *service) deleteExpiredSessions(ctx context.Context) error {
	return s.repository.DeleteExpiredSessions(ctx)
}

func validateSessionExpiration(ctx context.Context, expiresAt time.Time) error {
	if !expiresAt.After(time.Now()) {
		return coreerror.New(
			i18n.M(ctx, i18n.K.CoreUserTokenExpiredDate),
			false,
		)
	}

	return nil
}
