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

func Test_deleteHandler(t *testing.T) {
	t.Run("returns 204 No Content on success", func(t *testing.T) {
		controller := gomock.NewController(t)
		defer controller.Finish()

		id := uuid.New()
		commands := ratelimit.NewMockedCommands(controller)
		commands.EXPECT().Delete(gomock.Any(), id).Return(nil)

		engine := gin.New()
		engine.DELETE("/api/rate-limits/:id", deleteHandler{commands}.handle)

		recorder := httptest.NewRecorder()
		engine.ServeHTTP(
			recorder,
			httptest.NewRequest("DELETE", "/api/rate-limits/"+id.String(), nil),
		)

		assert.Equal(t, http.StatusNoContent, recorder.Code)
	})

	t.Run("returns 404 for invalid id", func(t *testing.T) {
		engine := gin.New()
		engine.DELETE("/api/rate-limits/:id", deleteHandler{nil}.handle)

		recorder := httptest.NewRecorder()
		engine.ServeHTTP(
			recorder,
			httptest.NewRequest("DELETE", "/api/rate-limits/not-a-uuid", nil),
		)

		assert.Equal(t, http.StatusNotFound, recorder.Code)
	})

	t.Run("panics when command returns error", func(t *testing.T) {
		controller := gomock.NewController(t)
		defer controller.Finish()

		id := uuid.New()
		commands := ratelimit.NewMockedCommands(controller)
		commands.EXPECT().Delete(gomock.Any(), id).Return(assert.AnError)

		engine := gin.New()
		engine.DELETE("/api/rate-limits/:id", deleteHandler{commands}.handle)

		recorder := httptest.NewRecorder()
		assert.Panics(t, func() {
			engine.ServeHTTP(
				recorder,
				httptest.NewRequest("DELETE", "/api/rate-limits/"+id.String(), nil),
			)
		})
	})
}
