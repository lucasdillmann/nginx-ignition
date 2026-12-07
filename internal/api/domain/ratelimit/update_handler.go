package ratelimit

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/api/core/converter"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
)

type updateHandler struct {
	commands ratelimit.Commands
}

func (h updateHandler) handle(ctx *gin.Context) {
	payload := &rateLimitRequestDTO{}
	if err := ctx.BindJSON(payload); err != nil {
		panic(err)
	}

	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil || id == uuid.Nil {
		ctx.Status(http.StatusNotFound)
		return
	}

	domainModel := converter.Wrap2(ctx.Request.Context(), toDomain, id, payload)

	if err = h.commands.Save(ctx.Request.Context(), domainModel); err != nil {
		panic(err)
	}

	ctx.Status(http.StatusNoContent)
}
