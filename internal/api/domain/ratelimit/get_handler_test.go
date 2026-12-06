package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
)

func Test_getHandler(t *testing.T) {
	t.Run("returns 200 OK with rate limit", func(t *testing.T) {
		controller := gomock.NewController(t)
		defer controller.Finish()

		rateLimit := newRateLimit()
		commands := ratelimit.NewMockedCommands(controller)
		commands.EXPECT().Get(gomock.Any(), rateLimit.ID).Return(rateLimit, nil)

		engine := gin.New()
		engine.GET("/api/rate-limits/:id", getHandler{commands}.handle)

		recorder := httptest.NewRecorder()
		engine.ServeHTTP(
			recorder,
			httptest.NewRequest("GET", "/api/rate-limits/"+rateLimit.ID.String(), nil),
		)

		assert.Equal(t, http.StatusOK, recorder.Code)
	})

	t.Run("returns 404 when not found", func(t *testing.T) {
		controller := gomock.NewController(t)
		defer controller.Finish()

		id := uuid.New()
		commands := ratelimit.NewMockedCommands(controller)
		commands.EXPECT().Get(gomock.Any(), id).Return(nil, nil)

		engine := gin.New()
		engine.GET("/api/rate-limits/:id", getHandler{commands}.handle)

		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, httptest.NewRequest("GET", "/api/rate-limits/"+id.String(), nil))

		assert.Equal(t, http.StatusNotFound, recorder.Code)
	})

	t.Run("returns 404 for invalid id", func(t *testing.T) {
		engine := gin.New()
		engine.GET("/api/rate-limits/:id", getHandler{nil}.handle)

		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, httptest.NewRequest("GET", "/api/rate-limits/not-a-uuid", nil))

		assert.Equal(t, http.StatusNotFound, recorder.Code)
	})
}
