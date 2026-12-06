package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pagination"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
)

func Test_listHandler(t *testing.T) {
	t.Run("returns 200 OK with page", func(t *testing.T) {
		controller := gomock.NewController(t)
		defer controller.Finish()

		commands := ratelimit.NewMockedCommands(controller)
		commands.EXPECT().
			List(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(pagination.Of([]ratelimit.RateLimit{*newRateLimit()}), nil)

		engine := gin.New()
		engine.GET("/api/rate-limits", listHandler{commands}.handle)

		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, httptest.NewRequest("GET", "/api/rate-limits", nil))

		assert.Equal(t, http.StatusOK, recorder.Code)
	})
}
