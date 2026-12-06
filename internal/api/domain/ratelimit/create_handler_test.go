package ratelimit

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func Test_createHandler(t *testing.T) {
	t.Run("returns 201 Created on success", func(t *testing.T) {
		controller := gomock.NewController(t)
		defer controller.Finish()

		payload := newRateLimitRequestDTO()
		commands := ratelimit.NewMockedCommands(controller)
		commands.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)

		engine := gin.New()
		engine.POST("/api/rate-limits", createHandler{commands}.handle)

		body, _ := json.Marshal(payload)
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest("POST", "/api/rate-limits", bytes.NewBuffer(body))
		request.Header.Set("Content-Type", "application/json")
		engine.ServeHTTP(recorder, request)

		assert.Equal(t, http.StatusCreated, recorder.Code)
	})

	t.Run("panics on invalid JSON", func(t *testing.T) {
		engine := gin.New()
		engine.POST("/api/rate-limits", createHandler{nil}.handle)

		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(
			"POST",
			"/api/rate-limits",
			bytes.NewBufferString("invalid json"),
		)
		request.Header.Set("Content-Type", "application/json")

		assert.Panics(t, func() { engine.ServeHTTP(recorder, request) })
	})

	t.Run("panics when command returns error", func(t *testing.T) {
		controller := gomock.NewController(t)
		defer controller.Finish()

		payload := newRateLimitRequestDTO()
		commands := ratelimit.NewMockedCommands(controller)
		commands.EXPECT().Save(gomock.Any(), gomock.Any()).Return(assert.AnError)

		engine := gin.New()
		engine.POST("/api/rate-limits", createHandler{commands}.handle)

		body, _ := json.Marshal(payload)
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest("POST", "/api/rate-limits", bytes.NewBuffer(body))
		request.Header.Set("Content-Type", "application/json")

		assert.Panics(t, func() { engine.ServeHTTP(recorder, request) })
	})
}
