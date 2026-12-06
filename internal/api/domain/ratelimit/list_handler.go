package ratelimit

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/lucasdillmann/nginx-ignition/internal/api/core/pagination"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
)

type listHandler struct {
	commands ratelimit.Commands
}

func extractEnabledOnlyFilter(ctx *gin.Context) (*bool, error) {
	raw := strings.TrimSpace(ctx.Query("enabledOnly"))
	if raw == "" {
		return nil, nil
	}

	value, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, err
	}

	return &value, nil
}

func (h listHandler) handle(ctx *gin.Context) {
	pageSize, pageNumber, searchTerms, err := pagination.ExtractPaginationParameters(ctx)
	if err != nil {
		panic(err)
	}

	enabledOnly, err := extractEnabledOnlyFilter(ctx)
	if err != nil {
		panic(err)
	}

	page, err := h.commands.List(
		ctx.Request.Context(),
		pageSize,
		pageNumber,
		searchTerms,
		enabledOnly,
	)
	if err != nil {
		panic(err)
	}

	ctx.JSON(http.StatusOK, pagination.Convert(page, toResponseDTO))
}
