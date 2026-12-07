package provider

import (
	"context"
	"strings"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/cache"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/host"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/settings"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/stream"
)

type SupportType string

const (
	DynamicSupportType SupportType = "DYNAMIC"
	StaticSupportType  SupportType = "STATIC"
	NoneSupportType    SupportType = "NONE"
)

type SupportedFeatures struct {
	TLSSNI      SupportType //nolint:misspell
	StreamType  SupportType
	RunCodeType SupportType
	StatsType   SupportType
	GRPCType    SupportType
}

type Context struct {
	Context           context.Context
	Paths             *Paths
	SupportedFeatures *SupportedFeatures
	Cfg               *settings.Settings
	Hosts             []host.Host
	Streams           []stream.Stream
	Caches            []cache.Cache
	RateLimits        []ratelimit.RateLimit
	GeoIPAvailable    bool
}

type Paths struct {
	Base   string
	Config string
	Logs   string
	Cache  string
	Temp   string
}

type Provider interface {
	Provide(ctx *Context) ([]File, error)
}

type File struct {
	Name     string
	Contents string
	Binary   bool
}

func (f *File) Bytes() []byte {
	if f.Binary {
		return []byte(f.Contents)
	}

	return []byte(f.FormattedContents())
}

func (f *File) FormattedContents() string {
	indentLevel := 0
	indentValue := strings.Repeat(" ", 4)
	originalLines := strings.Split(f.Contents, "\n")
	formattedLines := make([]string, 0, len(originalLines))

	for index, line := range originalLines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" && index == 0 {
			continue
		}

		if strings.HasSuffix(trimmed, "}") && !strings.Contains(trimmed, "{") {
			if indentLevel > 0 {
				indentLevel--
			}
		}

		indentedLine := strings.Repeat(indentValue, indentLevel) + trimmed
		formattedLines = append(formattedLines, indentedLine)

		if strings.HasSuffix(trimmed, "{") && !strings.HasSuffix(trimmed, "};") {
			indentLevel++
		}
	}

	return strings.Join(formattedLines, "\n")
}
