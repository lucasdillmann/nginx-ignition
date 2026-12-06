package ratelimit

import (
	"context"
	"strings"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/validation"
)

type validator struct {
	delegate   *validation.ConsistencyValidator
	repository Repository
}

func newValidator(repository Repository) *validator {
	return &validator{
		delegate:   validation.NewValidator(),
		repository: repository,
	}
}

func (v *validator) validate(ctx context.Context, rateLimit *RateLimit) error {
	if err := v.validateName(ctx, rateLimit); err != nil {
		return err
	}

	if err := v.validateEnabled(ctx, rateLimit); err != nil {
		return err
	}

	v.validateRateUnit(ctx, rateLimit.RateUnit)
	v.validateLogLevel(ctx, rateLimit.LogLevel)
	v.validateTrackingMode(ctx, rateLimit)

	if rateLimit.RateLimit < 1 {
		v.delegate.Add("rateLimit", i18n.M(ctx, i18n.K.CommonCannotBeZero))
	}

	if rateLimit.Burst < 0 {
		v.delegate.Add("burst", i18n.M(ctx, i18n.K.CommonCannotBeNegative))
	}

	if rateLimit.ZoneSizeMB < 1 {
		v.delegate.Add("zoneSizeMb", i18n.M(ctx, i18n.K.CommonCannotBeZero))
	}

	if !rejectionStatusCodeRange.Contains(rateLimit.RejectionStatusCode) {
		v.delegate.Add(
			"rejectionStatusCode",
			i18n.M(ctx, i18n.K.CommonBetweenValues).
				V("min", rejectionStatusCodeRange.Min).
				V("max", rejectionStatusCodeRange.Max),
		)
	}

	return v.delegate.Result()
}

func (v *validator) validateName(ctx context.Context, rateLimit *RateLimit) error {
	if strings.TrimSpace(rateLimit.Name) == "" {
		v.delegate.Add("name", i18n.M(ctx, i18n.K.CommonValueMissing))
		return nil
	}

	nameInUse, err := v.repository.NameExists(ctx, rateLimit.Name, rateLimit.ID)
	if err != nil {
		return err
	}

	if nameInUse {
		v.delegate.Add("name", i18n.M(ctx, i18n.K.CoreRatelimitDuplicatedName))
	}

	return nil
}

func (v *validator) validateEnabled(ctx context.Context, rateLimit *RateLimit) error {
	if rateLimit.Enabled {
		return nil
	}

	inUse, err := v.repository.InUseByID(ctx, rateLimit.ID)
	if err != nil {
		return err
	}

	if inUse {
		v.delegate.Add("enabled", i18n.M(ctx, i18n.K.CoreRatelimitCannotDisableInUse))
	}

	return nil
}

func (v *validator) validateRateUnit(ctx context.Context, unit RateUnit) {
	switch unit {
	case SecondRateUnit, MinuteRateUnit:
	default:
		v.delegate.Add("rateUnit", i18n.M(ctx, i18n.K.CoreRatelimitInvalidRateUnit))
	}
}

func (v *validator) validateLogLevel(ctx context.Context, level LogLevel) {
	switch level {
	case InfoLogLevel, NoticeLogLevel, WarnLogLevel, ErrorLogLevel:
	default:
		v.delegate.Add("logLevel", i18n.M(ctx, i18n.K.CoreRatelimitInvalidLogLevel))
	}
}

func (v *validator) validateTrackingMode(ctx context.Context, rateLimit *RateLimit) {
	switch rateLimit.TrackingMode {
	case RemoteAddrTrackingMode,
		BinaryRemoteAddrTrackingMode,
		HTTPXForwardedForTrackingMode,
		HTTPXRealIPTrackingMode,
		RemoteUserTrackingMode,
		HTTPUserAgentTrackingMode,
		HTTPCookieTrackingMode,
		HTTPAuthorizationTrackingMode,
		RequestIDTrackingMode:
		return
	case CustomTrackingMode:
		if rateLimit.CustomTrackingKey == nil ||
			strings.TrimSpace(*rateLimit.CustomTrackingKey) == "" {
			v.delegate.Add(
				"customTrackingKey",
				i18n.M(ctx, i18n.K.CoreRatelimitCustomTrackingKeyRequired),
			)
			return
		}

		if !customTrackingKeyPattern.MatchString(strings.TrimSpace(*rateLimit.CustomTrackingKey)) {
			v.delegate.Add(
				"customTrackingKey",
				i18n.M(ctx, i18n.K.CoreRatelimitInvalidCustomTrackingKey),
			)
		}

		return
	default:
		v.delegate.Add("trackingMode", i18n.M(ctx, i18n.K.CoreRatelimitInvalidTrackingMode))
	}
}
