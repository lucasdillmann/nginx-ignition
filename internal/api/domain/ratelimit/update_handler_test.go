package ratelimit

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
)

func Test_updateHandler(t *testing.T) {
	t.Run("returns 204 No Content on success", func(t *testing.T) {
		controller := gomock.NewController(t)
		defer controller.Finish()

		id := uuid.New()
		payload := newRateLimitRequestDTO()
		commands := ratelimit.NewMockedCommands(controller)
		commands.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)

		engine := gin.New()
		engine.PUT("/api/rate-limits/:id", updateHandler{commands}.handle)

		body, _ := json.Marshal(payload)
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(
			"PUT",
			"/api/rate-limits/"+id.String(),
			bytes.NewBuffer(body),
		)
		request.Header.Set("Content-Type", "application/json")
		engine.ServeHTTP(recorder, request)

		assert.Equal(t, http.StatusNoContent, recorder.Code)
	})

	t.Run("returns 404 for invalid id", func(t *testing.T) {
		engine := gin.New()
		engine.PUT("/api/rate-limits/:id", updateHandler{nil}.handle)

		body, _ := json.Marshal(newRateLimitRequestDTO())
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest("PUT", "/api/rate-limits/not-a-uuid", bytes.NewBuffer(body))
		request.Header.Set("Content-Type", "application/json")
		engine.ServeHTTP(recorder, request)

		assert.Equal(t, http.StatusNotFound, recorder.Code)
	})
}
