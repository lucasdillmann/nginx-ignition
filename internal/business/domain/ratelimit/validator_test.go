package ratelimit

import (
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/stretchr/testify/assert"
)

func newValidatorMockedRepository(t *testing.T) *MockedRepository {
	ctrl := gomock.NewController(t)
	repo := NewMockedRepository(ctrl)
	repo.EXPECT().InUseByID(gomock.Any(), gomock.Any()).Return(false, nil).AnyTimes()
	repo.EXPECT().NameExists(gomock.Any(), gomock.Any(), gomock.Any()).Return(false, nil).AnyTimes()
	return repo
}

func Test_validator(t *testing.T) {
	t.Run("valid rate limit passes", func(t *testing.T) {
		err := newValidator(newValidatorMockedRepository(t)).validate(t.Context(), newRateLimit())
		assert.NoError(t, err)
	})

	t.Run("name is required", func(t *testing.T) {
		rateLimit := newRateLimit()
		rateLimit.Name = "   "

		err := newValidator(newValidatorMockedRepository(t)).validate(t.Context(), rateLimit)
		assert.Error(t, err)
	})

	t.Run("rate limit must be at least 1", func(t *testing.T) {
		rateLimit := newRateLimit()
		rateLimit.RateLimit = 0

		err := newValidator(newValidatorMockedRepository(t)).validate(t.Context(), rateLimit)
		assert.Error(t, err)
	})

	t.Run("burst cannot be negative", func(t *testing.T) {
		rateLimit := newRateLimit()
		rateLimit.Burst = -1

		err := newValidator(newValidatorMockedRepository(t)).validate(t.Context(), rateLimit)
		assert.Error(t, err)
	})

	t.Run("zone size must be at least 1", func(t *testing.T) {
		rateLimit := newRateLimit()
		rateLimit.ZoneSizeMB = 0

		err := newValidator(newValidatorMockedRepository(t)).validate(t.Context(), rateLimit)
		assert.Error(t, err)
	})

	t.Run("rejection status code must be between 400 and 599", func(t *testing.T) {
		rateLimit := newRateLimit()
		rateLimit.RejectionStatusCode = 200

		err := newValidator(newValidatorMockedRepository(t)).validate(t.Context(), rateLimit)
		assert.Error(t, err)
	})

	t.Run("invalid rate unit", func(t *testing.T) {
		rateLimit := newRateLimit()
		rateLimit.RateUnit = "HOUR"

		err := newValidator(newValidatorMockedRepository(t)).validate(t.Context(), rateLimit)
		assert.Error(t, err)
	})

	t.Run("invalid log level", func(t *testing.T) {
		rateLimit := newRateLimit()
		rateLimit.LogLevel = "CRITICAL"

		err := newValidator(newValidatorMockedRepository(t)).validate(t.Context(), rateLimit)
		assert.Error(t, err)
	})

	t.Run("invalid tracking mode", func(t *testing.T) {
		rateLimit := newRateLimit()
		rateLimit.TrackingMode = "NOPE"

		err := newValidator(newValidatorMockedRepository(t)).validate(t.Context(), rateLimit)
		assert.Error(t, err)
	})

	t.Run("custom tracking mode requires a key", func(t *testing.T) {
		rateLimit := newRateLimit()
		rateLimit.TrackingMode = CustomTrackingMode
		rateLimit.CustomTrackingKey = nil

		err := newValidator(newValidatorMockedRepository(t)).validate(t.Context(), rateLimit)
		assert.Error(t, err)
	})

	t.Run("cannot disable a rate limit that is in use", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := NewMockedRepository(ctrl)
		repo.EXPECT().InUseByID(gomock.Any(), gomock.Any()).Return(true, nil).AnyTimes()
		repo.EXPECT().
			NameExists(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(false, nil).
			AnyTimes()

		rateLimit := newRateLimit()
		rateLimit.Enabled = false

		err := newValidator(repo).validate(t.Context(), rateLimit)
		assert.Error(t, err)
	})

	t.Run("custom tracking mode with key passes", func(t *testing.T) {
		keys := []string{
			"$http_x_api_key",
			"$remote_addr:$http_x_forwarded_for",
			"user_$remote_user",
			"$scheme$host$request_uri",
			"$remote_addr$http_user_agent",
		}

		for _, key := range keys {
			rateLimit := newRateLimit()
			rateLimit.TrackingMode = CustomTrackingMode
			rateLimit.CustomTrackingKey = new(key)

			err := newValidator(newValidatorMockedRepository(t)).validate(t.Context(), rateLimit)
			assert.NoError(t, err)
		}
	})

	t.Run("custom tracking mode rejects unsafe key", func(t *testing.T) {
		keys := []string{
			"$remote_addr;\ninclude /etc/passwd;",
			"$remote_addr 'bad'",
			"$remote_addr{bad}",
			"$remote_addr;bad",
			"$remote_addr bad",
			"$",
			"$-bad",
		}

		for _, key := range keys {
			rateLimit := newRateLimit()
			rateLimit.TrackingMode = CustomTrackingMode
			rateLimit.CustomTrackingKey = new(key)

			err := newValidator(newValidatorMockedRepository(t)).validate(t.Context(), rateLimit)
			assert.Error(t, err)
		}
	})
}
