package ratelimit

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func Test_service(t *testing.T) {
	t.Run("Save", func(t *testing.T) {
		t.Run("valid rate limit saves successfully", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			rateLimit := newRateLimit()

			repository := NewMockedRepository(ctrl)
			repository.EXPECT().Save(t.Context(), rateLimit).Return(nil)
			repository.EXPECT().
				NameExists(t.Context(), rateLimit.Name, rateLimit.ID).
				Return(false, nil)
			repository.EXPECT().InUseByID(t.Context(), rateLimit.ID).Return(false, nil).AnyTimes()

			err := newCommands(repository).Save(t.Context(), rateLimit)
			assert.NoError(t, err)
		})

		t.Run("invalid rate limit returns validation error", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			rateLimit := newRateLimit()
			rateLimit.Name = ""

			repository := NewMockedRepository(ctrl)
			err := newCommands(repository).Save(t.Context(), rateLimit)

			assert.Error(t, err)
		})

		t.Run("cannot disable a rate limit that is in use", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			rateLimit := newRateLimit()
			rateLimit.Enabled = false

			repository := NewMockedRepository(ctrl)
			repository.EXPECT().
				NameExists(t.Context(), rateLimit.Name, rateLimit.ID).
				Return(false, nil)
			repository.EXPECT().InUseByID(t.Context(), rateLimit.ID).Return(true, nil)

			err := newCommands(repository).Save(t.Context(), rateLimit)
			assert.Error(t, err)
		})

		t.Run("can disable a rate limit that is not in use", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			rateLimit := newRateLimit()
			rateLimit.Enabled = false

			repository := NewMockedRepository(ctrl)
			repository.EXPECT().
				NameExists(t.Context(), rateLimit.Name, rateLimit.ID).
				Return(false, nil)
			repository.EXPECT().InUseByID(t.Context(), rateLimit.ID).Return(false, nil)
			repository.EXPECT().Save(t.Context(), rateLimit).Return(nil)

			err := newCommands(repository).Save(t.Context(), rateLimit)
			assert.NoError(t, err)
		})
	})

	t.Run("Delete", func(t *testing.T) {
		t.Run("deletes successfully when not in use", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()
			repository := NewMockedRepository(ctrl)
			repository.EXPECT().InUseByID(t.Context(), id).Return(false, nil)
			repository.EXPECT().DeleteByID(t.Context(), id).Return(nil)

			err := newCommands(repository).Delete(t.Context(), id)
			assert.NoError(t, err)
		})

		t.Run("fails when in use", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()
			repository := NewMockedRepository(ctrl)
			repository.EXPECT().InUseByID(t.Context(), id).Return(true, nil)

			err := newCommands(repository).Delete(t.Context(), id)
			assert.Error(t, err)
		})
	})

	t.Run("Get", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		id := uuid.New()
		expected := newRateLimit()
		repository := NewMockedRepository(ctrl)
		repository.EXPECT().FindByID(t.Context(), id).Return(expected, nil)

		result, err := newCommands(repository).Get(t.Context(), id)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("IsEnabled", func(t *testing.T) {
		t.Run("returns true for enabled rate limit", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()
			repository := NewMockedRepository(ctrl)
			repository.EXPECT().FindByID(t.Context(), id).Return(newRateLimit(), nil)

			enabled, err := newCommands(repository).IsEnabled(t.Context(), id)
			require.NoError(t, err)
			require.NotNil(t, enabled)
			assert.True(t, *enabled)
		})

		t.Run("returns false for disabled rate limit", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()
			rateLimit := newRateLimit()
			rateLimit.Enabled = false
			repository := NewMockedRepository(ctrl)
			repository.EXPECT().FindByID(t.Context(), id).Return(rateLimit, nil)

			enabled, err := newCommands(repository).IsEnabled(t.Context(), id)
			require.NoError(t, err)
			require.NotNil(t, enabled)
			assert.False(t, *enabled)
		})

		t.Run("returns nil when not found", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()
			repository := NewMockedRepository(ctrl)
			repository.EXPECT().FindByID(t.Context(), id).Return(nil, nil)

			enabled, err := newCommands(repository).IsEnabled(t.Context(), id)
			require.NoError(t, err)
			assert.Nil(t, enabled)
		})
	})

	t.Run("GetAllInUse", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		repository := NewMockedRepository(ctrl)
		repository.EXPECT().FindAllInUse(t.Context()).Return([]RateLimit{*newRateLimit()}, nil)

		result, err := newCommands(repository).GetAllInUse(t.Context())
		require.NoError(t, err)
		assert.Len(t, result, 1)
	})
}
