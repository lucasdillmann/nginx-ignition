package ratelimit

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/api/core/converter"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
)

type createHandler struct {
	commands ratelimit.Commands
}

func (h createHandler) handle(ctx *gin.Context) {
	payload := &rateLimitRequestDTO{}
	if err := ctx.BindJSON(payload); err != nil {
		panic(err)
	}

	id := uuid.New()
	domainModel := converter.Wrap2(ctx.Request.Context(), toDomain, id, payload)

	if err := h.commands.Save(ctx.Request.Context(), domainModel); err != nil {
		panic(err)
	}

	ctx.JSON(http.StatusCreated, toResponseDTO(domainModel))
}
