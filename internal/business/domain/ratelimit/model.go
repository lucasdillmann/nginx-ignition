package ratelimit

import (
	"github.com/google/uuid"
)

type RateUnit string

const (
	SecondRateUnit RateUnit = "SECOND"
	MinuteRateUnit RateUnit = "MINUTE"
)

type LogLevel string

const (
	InfoLogLevel   LogLevel = "INFO"
	NoticeLogLevel LogLevel = "NOTICE"
	WarnLogLevel   LogLevel = "WARN"
	ErrorLogLevel  LogLevel = "ERROR"
)

type TrackingMode string

const (
	RemoteAddrTrackingMode        TrackingMode = "REMOTE_ADDR"
	BinaryRemoteAddrTrackingMode  TrackingMode = "BINARY_REMOTE_ADDR"
	HTTPXForwardedForTrackingMode TrackingMode = "HTTP_X_FORWARDED_FOR"
	HTTPXRealIPTrackingMode       TrackingMode = "HTTP_X_REAL_IP"
	RemoteUserTrackingMode        TrackingMode = "REMOTE_USER"
	HTTPUserAgentTrackingMode     TrackingMode = "HTTP_USER_AGENT"
	HTTPCookieTrackingMode        TrackingMode = "HTTP_COOKIE"
	HTTPAuthorizationTrackingMode TrackingMode = "HTTP_AUTHORIZATION"
	RequestIDTrackingMode         TrackingMode = "REQUEST_ID"
	CustomTrackingMode            TrackingMode = "CUSTOM"
)

type RateLimit struct {
	CustomTrackingKey   *string
	Name                string
	TrackingMode        TrackingMode
	RateUnit            RateUnit
	LogLevel            LogLevel
	ID                  uuid.UUID
	RateLimit           int
	Burst               int
	ZoneSizeMB          int
	RejectionStatusCode int
	Enabled             bool
	DryRun              bool
	NoDelay             bool
}
