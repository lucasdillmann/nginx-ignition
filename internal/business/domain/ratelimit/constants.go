package ratelimit

import (
	"regexp"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/valuerange"
)

const (
	DefaultRateLimit       = 10
	DefaultBurst           = 0
	DefaultZoneSizeMB      = 10
	DefaultRejectionStatus = 429
)

var (
	rejectionStatusCodeRange = valuerange.New(400, 599)
	customTrackingKeyPattern = regexp.MustCompile(`^(?:\$[A-Za-z0-9_]+|[A-Za-z0-9_.:\-])+$`)
)
