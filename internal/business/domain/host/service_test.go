package host

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pagination"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/accesslist"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/binding"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/cache"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/certificate"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/integration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/vpn"
)

func Test_service(t *testing.T) {
	t.Run("Save", func(t *testing.T) {
		t.Run("validates input before saving", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := NewMockedRepository(ctrl)
			integrationCmds := integration.NewMockedCommands(ctrl)
			vpnCmds := vpn.NewMockedCommands(ctrl)
			aclCmds := accesslist.NewMockedCommands(ctrl)
			cacheCmds := cache.NewMockedCommands(ctrl)
			bindingCmds := binding.NewMockedCommands(ctrl)
			certCmds := certificate.NewMockedCommands(ctrl)
			hostService := newCommands(
				repo,
				integrationCmds,
				vpnCmds,
				aclCmds,
				cacheCmds,
				nil,
				bindingCmds,
				certCmds,
				newTestPathValidator(),
			)

			input := newHost()
			input.Routes = nil

			repo.EXPECT().FindDefault(t.Context()).Return(nil, nil).AnyTimes()
			vpnCmds.EXPECT().GetAvailableDrivers(t.Context()).Return(nil, nil).AnyTimes()
			bindingCmds.EXPECT().
				Validate(t.Context(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil)

			err := hostService.Save(t.Context(), input)
			assert.Error(t, err)
		})

		t.Run("saves valid host", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := NewMockedRepository(ctrl)
			integrationCmds := integration.NewMockedCommands(ctrl)
			vpnCmds := vpn.NewMockedCommands(ctrl)
			aclCmds := accesslist.NewMockedCommands(ctrl)
			cacheCmds := cache.NewMockedCommands(ctrl)
			bindingCmds := binding.NewMockedCommands(ctrl)
			certCmds := certificate.NewMockedCommands(ctrl)
			hostService := newCommands(
				repo,
				integrationCmds,
				vpnCmds,
				aclCmds,
				cacheCmds,
				nil,
				bindingCmds,
				certCmds,
				newTestPathValidator(),
			)

			input := newHost()

			// Mocks for validation
			bindingCmds.EXPECT().
				Validate(t.Context(), "bindings", 0, &input.Bindings[0], gomock.Any()).
				Return(nil)
			vpnCmds.EXPECT().GetAvailableDrivers(t.Context()).Return(nil, nil).AnyTimes()
			repo.EXPECT().Save(t.Context(), input).Return(nil)

			err := hostService.Save(t.Context(), input)
			assert.NoError(t, err)
		})
	})

	t.Run("Delete", func(t *testing.T) {
		t.Run("delegates to repository", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := NewMockedRepository(ctrl)
			hostService := newCommands(
				repo,
				nil,
				nil,
				nil,
				nil,
				nil,
				nil,
				nil,
				newTestPathValidator(),
			)
			id := uuid.New()

			repo.EXPECT().DeleteByID(t.Context(), id).Return(nil)

			err := hostService.Delete(t.Context(), id)
			assert.NoError(t, err)
		})
	})

	t.Run("List", func(t *testing.T) {
		t.Run("delegates to repository", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := NewMockedRepository(ctrl)
			hostService := newCommands(
				repo,
				nil,
				nil,
				nil,
				nil,
				nil,
				nil,
				nil,
				newTestPathValidator(),
			)
			pageSize := 10
			pageNumber := 1
			search := new("term")

			expectedPage := &pagination.Page[Host]{}
			repo.EXPECT().
				FindPage(t.Context(), pageSize, pageNumber, search).
				Return(expectedPage, nil)

			page, err := hostService.List(t.Context(), pageSize, pageNumber, search)
			assert.NoError(t, err)
			assert.Equal(t, expectedPage, page)
		})
	})

	t.Run("Get", func(t *testing.T) {
		t.Run("delegates to repository", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := NewMockedRepository(ctrl)
			hostService := newCommands(
				repo,
				nil,
				nil,
				nil,
				nil,
				nil,
				nil,
				nil,
				newTestPathValidator(),
			)
			id := uuid.New()

			expectedHost := newHost()
			repo.EXPECT().FindByID(t.Context(), id).Return(expectedHost, nil)

			result, err := hostService.Get(t.Context(), id)
			assert.NoError(t, err)
			assert.Equal(t, expectedHost, result)
		})
	})

	t.Run("GetAllEnabled", func(t *testing.T) {
		t.Run("delegates to repository", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := NewMockedRepository(ctrl)
			hostService := newCommands(
				repo,
				nil,
				nil,
				nil,
				nil,
				nil,
				nil,
				nil,
				newTestPathValidator(),
			)

			expectedHosts := []Host{*newHost()}
			repo.EXPECT().FindAllEnabled(t.Context()).Return(expectedHosts, nil)

			result, err := hostService.GetAllEnabled(t.Context())
			assert.NoError(t, err)
			assert.Equal(t, expectedHosts, result)
		})
	})

	t.Run("Exists", func(t *testing.T) {
		t.Run("delegates to repository", func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := NewMockedRepository(ctrl)
			hostService := newCommands(
				repo,
				nil,
				nil,
				nil,
				nil,
				nil,
				nil,
				nil,
				newTestPathValidator(),
			)
			id := uuid.New()

			repo.EXPECT().ExistsByID(t.Context(), id).Return(true, nil)

			exists, err := hostService.Exists(t.Context(), id)
			assert.NoError(t, err)
			assert.True(t, exists)
		})
	})
}
