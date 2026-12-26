package integration

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/coreerror"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pagination"
)

func Test_service(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		t.Run("returns integration when found", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			expected := newIntegration()

			repository := NewMockedRepository(ctrl)
			repository.EXPECT().FindByID(t.Context(), expected.ID).Return(expected, nil)

			integrationService := newService(
				repository,
				func() []Driver { return nil },
				newTestPathValidator(),
			)
			result, err := integrationService.Get(t.Context(), expected.ID)

			assert.NoError(t, err)
			assert.Equal(t, expected, result)
		})
	})

	t.Run("Delete", func(t *testing.T) {
		t.Run("deletes successfully when not in use", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()
			repository := NewMockedRepository(ctrl)
			repository.EXPECT().InUseByID(t.Context(), id).Return(new(false), nil)
			repository.EXPECT().DeleteByID(t.Context(), id).Return(nil)

			integrationService := newService(
				repository,
				func() []Driver { return nil },
				newTestPathValidator(),
			)
			err := integrationService.Delete(t.Context(), id)

			assert.NoError(t, err)
		})

		t.Run("returns error when in use", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()
			repository := NewMockedRepository(ctrl)
			repository.EXPECT().InUseByID(t.Context(), id).Return(new(true), nil)

			integrationService := newService(
				repository,
				func() []Driver { return nil },
				newTestPathValidator(),
			)
			err := integrationService.Delete(t.Context(), id)

			require.Error(t, err)
			var coreErr *coreerror.CoreError
			require.ErrorAs(t, err, &coreErr)
			assert.Equal(t, i18n.K.CoreIntegrationInUse, coreErr.Message.Key)
		})
	})

	t.Run("List", func(t *testing.T) {
		t.Run("returns paginated results", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			expectedPage := pagination.Of([]Integration{*newIntegration()})
			searchTerms := "test"

			repository := NewMockedRepository(ctrl)
			repository.EXPECT().
				FindPage(t.Context(), 10, 1, &searchTerms, false).
				Return(expectedPage, nil)

			integrationService := newService(
				repository,
				func() []Driver { return nil },
				newTestPathValidator(),
			)
			result, err := integrationService.List(t.Context(), 10, 1, &searchTerms, false)

			assert.NoError(t, err)
			assert.Equal(t, expectedPage, result)
		})
	})

	t.Run("Exists", func(t *testing.T) {
		t.Run("returns true when exists", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			id := uuid.New()
			repository := NewMockedRepository(ctrl)
			repository.EXPECT().ExistsByID(t.Context(), id).Return(new(true), nil)

			integrationService := newService(
				repository,
				func() []Driver { return nil },
				newTestPathValidator(),
			)
			result, err := integrationService.Exists(t.Context(), id)

			assert.NoError(t, err)
			assert.True(t, *result)
		})
	})

	t.Run("Save", func(t *testing.T) {
		t.Run("invalid integration returns validation error", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			integration := newIntegration()
			integration.Name = ""
			repository := NewMockedRepository(ctrl)
			repository.EXPECT().InUseByID(t.Context(), integration.ID).Return(new(false), nil)

			integrationService := newService(
				repository,
				func() []Driver { return nil },
				newTestPathValidator(),
			)
			err := integrationService.Save(t.Context(), integration)

			assert.Error(t, err)
		})
	})
}
