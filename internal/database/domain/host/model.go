package host

import (
	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type hostModel struct {
	bun.BaseModel `bun:"host"`

	AccessListID        *uuid.UUID           `bun:"access_list_id"`
	CacheID             *uuid.UUID           `bun:"cache_id"`
	RateLimits          []hostRateLimitModel `bun:"rel:has-many,join:id=host_id"`
	VPNs                []hostVpnModel       `bun:"rel:has-many,join:id=host_id"`
	DomainNames         []string             `bun:"domain_names,array"`
	Routes              []hostRouteModel     `bun:"rel:has-many,join:id=host_id"`
	Bindings            []hostBindingModel   `bun:"rel:has-many,join:id=host_id"`
	ID                  uuid.UUID            `bun:"id,pk"`
	DefaultServer       bool                 `bun:"default_server,notnull"`
	UseGlobalBindings   bool                 `bun:"use_global_bindings,notnull"`
	RedirectHTTPToHTTPS bool                 `bun:"redirect_http_to_https,notnull"`
	HTTP2Support        bool                 `bun:"http2_support,notnull"`
	WebsocketSupport    bool                 `bun:"websocket_support,notnull"`
	Enabled             bool                 `bun:"enabled,notnull"`
	StatsEnabled        bool                 `bun:"stats_enabled,notnull"`
}

type hostBindingModel struct {
	bun.BaseModel `bun:"host_binding"`

	CertificateID *uuid.UUID `bun:"certificate_id"`
	Type          string     `bun:"type,notnull"`
	IP            string     `bun:"ip,notnull"`
	Port          int        `bun:"port,notnull"`
	ID            uuid.UUID  `bun:"id,pk"`
	HostID        uuid.UUID  `bun:"host_id,notnull"`
}

type hostRateLimitModel struct {
	bun.BaseModel `bun:"host_rate_limit"`

	HostID      uuid.UUID `bun:"host_id,notnull"`
	RateLimitID uuid.UUID `bun:"rate_limit_id,notnull"`
	SortOrder   int       `bun:"sort_order,notnull"`
}

type hostVpnModel struct {
	bun.BaseModel `bun:"host_vpn"`

	Host          *string    `bun:"host"`
	CertificateID *uuid.UUID `bun:"certificate_id"`
	Name          string     `bun:"name,notnull"`
	HostID        uuid.UUID  `bun:"host_id,notnull"`
	VPNID         uuid.UUID  `bun:"vpn_id,notnull"`
	EnableHTTPS   bool       `bun:"enable_https,notnull"`
}

type hostRouteRateLimitModel struct {
	bun.BaseModel `bun:"host_route_rate_limit"`

	HostRouteID uuid.UUID `bun:"host_route_id,notnull"`
	RateLimitID uuid.UUID `bun:"rate_limit_id,notnull"`
	SortOrder   int       `bun:"sort_order,notnull"`
}

type hostRouteModel struct {
	bun.BaseModel           `bun:"host_route"`
	CustomSettings          *string                   `bun:"custom_settings"`
	IndexFile               *string                   `bun:"index_file"`
	CodeMainFunction        *string                   `bun:"code_main_function"`
	CodeContents            *string                   `bun:"code_contents"`
	RedirectCode            *int                      `bun:"redirect_code"`
	TargetURI               *string                   `bun:"target_uri"`
	IntegrationID           *uuid.UUID                `bun:"integration_id"`
	IntegrationOptionID     *string                   `bun:"integration_option_id"`
	CacheID                 *uuid.UUID                `bun:"cache_id"`
	CodeLanguage            *string                   `bun:"code_language"`
	StaticResponsePayload   *string                   `bun:"static_response_payload"`
	AccessListID            *uuid.UUID                `bun:"access_list_id"`
	StaticResponseHeaders   *string                   `bun:"static_response_headers"`
	StaticResponseCode      *int                      `bun:"static_response_code"`
	Type                    string                    `bun:"type,notnull"`
	SourcePath              string                    `bun:"source_path,notnull"`
	Protocol                string                    `bun:"protocol,notnull"`
	RateLimits              []hostRouteRateLimitModel `bun:"rel:has-many,join:id=host_route_id"`
	Priority                int                       `bun:"priority,notnull"`
	HostID                  uuid.UUID                 `bun:"host_id,notnull"`
	ID                      uuid.UUID                 `bun:"id,pk"`
	IncludeForwardHeaders   bool                      `bun:"include_forward_headers,notnull"`
	ProxySSLServerName      bool                      `bun:"proxy_ssl_server_name,notnull"`
	IgnoreSSLErrors         bool                      `bun:"ignore_ssl_errors,notnull"`
	KeepOriginalDomainName  bool                      `bun:"keep_original_domain_name,notnull"`
	DirectoryListingEnabled bool                      `bun:"directory_listing_enabled,notnull"`
	IntegrationUseHTTPS     bool                      `bun:"integration_use_https,notnull"`
	Enabled                 bool                      `bun:"enabled,notnull"`
}
