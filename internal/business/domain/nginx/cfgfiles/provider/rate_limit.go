package provider

import (
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
)

func rateLimitZoneName(rateLimit *ratelimit.RateLimit) string {
	idNoDashes := strings.ReplaceAll(rateLimit.ID.String(), "-", "")
	return "rate_limit_" + idNoDashes
}

func rateLimitKey(rateLimit *ratelimit.RateLimit) nginxRawConfig {
	if rateLimit.TrackingMode == ratelimit.CustomTrackingMode &&
		rateLimit.CustomTrackingKey != nil {
		return rawConfigFragment(strings.TrimSpace(*rateLimit.CustomTrackingKey))
	}

	return rawConfigFragment(nginxTrackingKey(rateLimit.TrackingMode))
}

func nginxTrackingKey(mode ratelimit.TrackingMode) string {
	switch mode {
	case ratelimit.RemoteAddrTrackingMode:
		return "$remote_addr"
	case ratelimit.BinaryRemoteAddrTrackingMode:
		return "$binary_remote_addr"
	case ratelimit.HTTPXForwardedForTrackingMode:
		return "$http_x_forwarded_for"
	case ratelimit.HTTPXRealIPTrackingMode:
		return "$http_x_real_ip"
	case ratelimit.RemoteUserTrackingMode:
		return "$remote_user"
	case ratelimit.HTTPUserAgentTrackingMode:
		return "$http_user_agent"
	case ratelimit.HTTPCookieTrackingMode:
		return "$http_cookie"
	case ratelimit.HTTPAuthorizationTrackingMode:
		return "$http_authorization"
	case ratelimit.RequestIDTrackingMode:
		return "$request_id"
	default:
		return ""
	}
}

func nginxRateUnit(unit ratelimit.RateUnit) string {
	if unit == ratelimit.MinuteRateUnit {
		return "r/m"
	}

	return "r/s"
}

func nginxLogLevel(level ratelimit.LogLevel) string {
	switch level {
	case ratelimit.InfoLogLevel:
		return "info"
	case ratelimit.NoticeLogLevel:
		return "notice"
	case ratelimit.ErrorLogLevel:
		return "error"
	default:
		return "warn"
	}
}

func buildRateLimitConfig(rateLimits []ratelimit.RateLimit, rateLimitIDs []uuid.UUID) string {
	applied := appliedRateLimits(rateLimits, rateLimitIDs)
	if len(applied) == 0 {
		return ""
	}

	builder := strings.Builder{}
	_, _ = builder.WriteString("\n")

	for _, rateLimit := range applied {
		_, _ = builder.WriteString("limit_req zone=")
		_, _ = builder.WriteString(rateLimitZoneName(rateLimit))

		if rateLimit.Burst > 0 {
			_, _ = builder.WriteString(" burst=")
			_, _ = builder.WriteString(strconv.Itoa(rateLimit.Burst))

			if rateLimit.NoDelay {
				_, _ = builder.WriteString(" nodelay")
			}
		}

		_, _ = builder.WriteString(";\n")
	}

	first := applied[0]

	_, _ = builder.WriteString("limit_req_status ")
	_, _ = builder.WriteString(strconv.Itoa(first.RejectionStatusCode))
	_, _ = builder.WriteString(";\n")
	_, _ = builder.WriteString("limit_req_dry_run ")
	_, _ = builder.WriteString(statusFlag(first.DryRun))
	_, _ = builder.WriteString(";\n")
	_, _ = builder.WriteString("limit_req_log_level ")
	_, _ = builder.WriteString(nginxLogLevel(first.LogLevel))
	_, _ = builder.WriteString(";\n")

	return builder.String()
}

func appliedRateLimits(
	rateLimits []ratelimit.RateLimit,
	rateLimitIDs []uuid.UUID,
) []*ratelimit.RateLimit {
	if len(rateLimitIDs) == 0 || len(rateLimits) == 0 {
		return nil
	}

	applied := make([]*ratelimit.RateLimit, 0, len(rateLimitIDs))
	for _, id := range rateLimitIDs {
		for index := range rateLimits {
			item := &rateLimits[index]
			if item.ID == id && item.Enabled {
				applied = append(applied, item)
				break
			}
		}
	}

	return applied
}
