package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/user"
)

type unlockHandler struct {
	commands user.Commands
}

func (h unlockHandler) handle(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.Status(http.StatusNotFound)
		return
	}

	if err = h.commands.Unlock(ctx.Request.Context(), id); err != nil {
		panic(err)
	}

	ctx.Status(http.StatusNoContent)
}
