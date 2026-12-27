package provider

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/coreerror"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/runtime"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/binding"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/cache"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/host"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/integration"
)

func Test_hostConfigurationProvider(t *testing.T) {
	t.Run("Provide", func(t *testing.T) {
		provider := &hostConfigurationProvider{}

		h := newHost()
		h.Routes = []host.Route{
			{
				Enabled:    true,
				Type:       host.ProxyRouteType,
				SourcePath: "/",
				TargetURI:  new("http://backend:8080"),
			},
		}

		ctx := newProviderContext(t)
		ctx.Hosts = []host.Host{h}
		ctx.Cfg = newSettings()

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		integrationCmds := integration.NewMockedCommands(ctrl)
		provider.integrationCommands = integrationCmds

		files, err := provider.Provide(ctx)
		assert.NoError(t, err)
		assert.Len(t, files, 1)
		assert.Equal(t, fmt.Sprintf("host-%s.conf", h.ID), files[0].Name)
		assert.Contains(t, files[0].Contents, "server_name _;")
		assert.Contains(t, files[0].Contents, "listen \"0.0.0.0:80\" default_server;")
		assert.Contains(t, files[0].Contents, "proxy_pass \"http://backend:8080\";")
	})

	t.Run("Provide with traffic stats enabled", func(t *testing.T) {
		provider := &hostConfigurationProvider{}

		h := newHost()
		h.FeatureSet.StatsEnabled = true
		h.Routes = []host.Route{
			{
				Enabled:    true,
				Type:       host.ProxyRouteType,
				SourcePath: "/",
				TargetURI:  new("http://backend:8080"),
			},
		}

		ctx := newProviderContext(t)
		ctx.Hosts = []host.Host{h}
		ctx.Cfg = newSettings()
		ctx.Cfg.Nginx.Stats.Enabled = true
		ctx.GeoIPAvailable = true
		ctx.SupportedFeatures.StatsType = StaticSupportType

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		integrationCmds := integration.NewMockedCommands(ctrl)
		provider.integrationCommands = integrationCmds

		files, err := provider.Provide(ctx)
		assert.NoError(t, err)
		assert.Len(t, files, 1)
		assert.Contains(t, files[0].Contents, fmt.Sprintf("set $stats_host_id \"%s\";", h.ID))
		assert.Contains(t, files[0].Contents, "vhost_traffic_status on;")
		assert.Contains(
			t,
			files[0].Contents,
			"vhost_traffic_status_filter_by_set_key $stats_host_id hosts;",
		)
		assert.Contains(
			t,
			files[0].Contents,
			"vhost_traffic_status_filter_by_set_key $geoip_country_code countryCode@host:$stats_host_id;",
		)
		assert.Contains(
			t,
			files[0].Contents,
			"vhost_traffic_status_filter_by_set_key $geoip_city_name city@domain:$server_name;",
		)
	})

	t.Run("Provide omits geoip filters when geoip is unavailable", func(t *testing.T) {
		provider := &hostConfigurationProvider{}

		h := newHost()
		h.FeatureSet.StatsEnabled = true
		h.Routes = []host.Route{
			{
				Enabled:    true,
				Type:       host.ProxyRouteType,
				SourcePath: "/",
				TargetURI:  new("http://backend:8080"),
			},
		}

		ctx := newProviderContext(t)
		ctx.Hosts = []host.Host{h}
		ctx.Cfg = newSettings()
		ctx.Cfg.Nginx.Stats.Enabled = true
		ctx.GeoIPAvailable = false
		ctx.SupportedFeatures.StatsType = StaticSupportType

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		integrationCmds := integration.NewMockedCommands(ctrl)
		provider.integrationCommands = integrationCmds

		files, err := provider.Provide(ctx)
		assert.NoError(t, err)
		assert.Len(t, files, 1)
		assert.NotContains(t, files[0].Contents, "$geoip_country_code")
		assert.NotContains(t, files[0].Contents, "$geoip_city_name")
		assert.Contains(
			t,
			files[0].Contents,
			"vhost_traffic_status_filter_by_set_key $stats_host_id hosts;",
		)
		assert.Contains(
			t,
			files[0].Contents,
			"vhost_traffic_status_filter_by_set_key $stats_user_agent userAgent@domain:$server_name;",
		)
	})

	t.Run("Provide with global traffic stats enabled", func(t *testing.T) {
		provider := &hostConfigurationProvider{}

		h := newHost()
		h.FeatureSet.StatsEnabled = false
		h.Routes = []host.Route{
			{
				Enabled:    true,
				Type:       host.ProxyRouteType,
				SourcePath: "/",
				TargetURI:  new("http://backend:8080"),
			},
		}

		ctx := newProviderContext(t)
		ctx.Hosts = []host.Host{h}
		ctx.Cfg = newSettings()
		ctx.Cfg.Nginx.Stats.Enabled = true
		ctx.Cfg.Nginx.Stats.AllHosts = true
		ctx.SupportedFeatures.StatsType = StaticSupportType

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		integrationCmds := integration.NewMockedCommands(ctrl)
		provider.integrationCommands = integrationCmds

		files, err := provider.Provide(ctx)
		assert.NoError(t, err)
		assert.Len(t, files, 1)
		assert.Contains(t, files[0].Contents, "vhost_traffic_status on;")
	})

	t.Run("BuildServerNames", func(t *testing.T) {
		provider := &hostConfigurationProvider{}

		t.Run("returns underscore for default server", func(t *testing.T) {
			h := &host.Host{
				DefaultServer: true,
			}
			assert.Equal(t, "server_name _;", provider.buildServerNames(h))
		})

		t.Run("returns space separated domain names", func(t *testing.T) {
			h := &host.Host{
				DomainNames: []string{
					"example.com",
					"www.example.com",
				},
			}
			assert.Equal(
				t,
				"server_name \"example.com\" \"www.example.com\";",
				provider.buildServerNames(h),
			)
		})
	})

	t.Run("BuildProxyPass", func(t *testing.T) {
		provider := &hostConfigurationProvider{}

		t.Run("returns simple proxy_pass", func(t *testing.T) {
			r := &host.Route{
				TargetURI: new("http://backend:8080"),
			}
			assert.Equal(t, "proxy_pass \"http://backend:8080\";", provider.buildProxyPass(r))
		})

		t.Run("sets Host header when KeepOriginalDomainName is true", func(t *testing.T) {
			r := &host.Route{
				TargetURI: new("http://backend:8080"),
				Settings: host.RouteSettings{
					KeepOriginalDomainName: true,
				},
			}
			result := provider.buildProxyPass(r)
			assert.Contains(t, result, `proxy_pass "http://backend:8080";`)
			assert.Contains(t, result, `proxy_set_header Host "backend:8080";`)
		})

		t.Run("handles custom target URI override", func(t *testing.T) {
			r := &host.Route{
				TargetURI: new("http://default:8080"),
			}
			result := provider.buildProxyPass(r, "http://override:9090")
			assert.Equal(t, `proxy_pass "http://override:9090";`, result)
		})

		t.Run("returns grpc_pass for grpc protocol", func(t *testing.T) {
			r := &host.Route{
				Protocol:  host.GRPCRouteProtocol,
				TargetURI: new("http://backend:8080"),
			}
			result := provider.buildProxyPass(r)
			assert.Equal(t, `grpc_pass "grpc://backend:8080";`, result)
		})

		t.Run("returns grpcs_pass for grpc protocol with https scheme", func(t *testing.T) {
			r := &host.Route{
				Protocol:  host.GRPCRouteProtocol,
				TargetURI: new("https://backend:443"),
			}
			result := provider.buildProxyPass(r)
			assert.Equal(t, `grpc_pass "grpcs://backend:443";`, result)
		})

		t.Run("sets Host header via grpc_set_header for grpc protocol", func(t *testing.T) {
			r := &host.Route{
				Protocol:  host.GRPCRouteProtocol,
				TargetURI: new("http://backend:8080"),
				Settings: host.RouteSettings{
					KeepOriginalDomainName: true,
				},
			}
			result := provider.buildProxyPass(r)
			assert.Contains(t, result, `grpc_pass "grpc://backend:8080";`)
			assert.Contains(t, result, `grpc_set_header Host "backend:8080";`)
		})
	})

	t.Run("BuildProtocolProxyVersion", func(t *testing.T) {
		provider := &hostConfigurationProvider{}

		t.Run("returns HTTP 1.0 when protocol is HTTP_1_0", func(t *testing.T) {
			r := &host.Route{Protocol: host.HTTP10RouteProtocol}
			assert.Equal(t, "proxy_http_version 1.0;", provider.buildProtocolProxyVersion(r))
		})

		t.Run("returns HTTP 1.1 by default", func(t *testing.T) {
			r := &host.Route{}
			assert.Equal(t, "proxy_http_version 1.1;", provider.buildProtocolProxyVersion(r))
		})

		t.Run("returns HTTP 1.1 for HTTP_1_1 protocol", func(t *testing.T) {
			r := &host.Route{Protocol: host.HTTP11RouteProtocol}
			assert.Equal(t, "proxy_http_version 1.1;", provider.buildProtocolProxyVersion(r))
		})

		t.Run("returns empty for grpc protocol", func(t *testing.T) {
			r := &host.Route{Protocol: host.GRPCRouteProtocol}
			assert.Equal(t, "", provider.buildProtocolProxyVersion(r))
		})
	})

	t.Run("ToGrpcURL", func(t *testing.T) {
		provider := &hostConfigurationProvider{}

		t.Run("converts http scheme to grpc", func(t *testing.T) {
			assert.Equal(t, "grpc://backend:8080", provider.toGrpcURL("http://backend:8080"))
		})

		t.Run("converts https scheme to grpcs", func(t *testing.T) {
			assert.Equal(t, "grpcs://backend:443", provider.toGrpcURL("https://backend:443"))
		})

		t.Run("leaves scheme-less uris unchanged", func(t *testing.T) {
			assert.Equal(t, "backend:8080", provider.toGrpcURL("backend:8080"))
		})

		t.Run("leaves grpc uris unchanged", func(t *testing.T) {
			assert.Equal(t, "grpc://backend:8080", provider.toGrpcURL("grpc://backend:8080"))
		})
	})

	t.Run("BuildRedirectRoute", func(t *testing.T) {
		provider := &hostConfigurationProvider{}
		ctx := newProviderContext(t)

		t.Run("generates redirect route config", func(t *testing.T) {
			r := &host.Route{
				SourcePath:   "/old",
				RedirectCode: new(301),
				TargetURI:    new("http://new.example.com"),
			}
			result := provider.buildRedirectRoute(ctx, r, host.FeatureSet{})
			assert.Contains(t, result, `location "/old" {`)
			assert.Contains(t, result, `return 301 "http://new.example.com";`)
		})
	})

	t.Run("BuildIntegrationRoute", func(t *testing.T) {
		provider := &hostConfigurationProvider{}
		ctx := newProviderContext(t)

		t.Run("generates integration route config with dns resolvers", func(t *testing.T) {
			integrationID := uuid.New()
			r := &host.Route{
				SourcePath: "/api",
				Integration: &host.RouteIntegrationConfig{
					IntegrationID: integrationID,
					OptionID:      "opt-1",
				},
			}

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			integrationCmds := integration.NewMockedCommands(ctrl)
			integrationCmds.EXPECT().
				GetOptionURL(gomock.Any(), integrationID, "opt-1").
				Return(new("http://1.2.3.4:80"), []string{"8.8.8.8", "8.8.4.4"}, nil)
			provider.integrationCommands = integrationCmds

			result, err := provider.buildIntegrationRoute(ctx, r, host.FeatureSet{})
			assert.NoError(t, err)
			assert.Contains(t, result, `location "/api" {`)
			assert.Contains(t, result, `resolver "8.8.8.8" "8.8.4.4" valid=5s;`)
			assert.Contains(t, result, `proxy_pass "http://1.2.3.4:80";`)
		})

		t.Run("generates integration route config with target URI", func(t *testing.T) {
			integrationID := uuid.New()
			r := &host.Route{
				SourcePath: "/api",
				TargetURI:  new("/v1/resource"),
				Integration: &host.RouteIntegrationConfig{
					IntegrationID: integrationID,
					OptionID:      "opt-1",
				},
			}

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			integrationCmds := integration.NewMockedCommands(ctrl)
			integrationCmds.EXPECT().
				GetOptionURL(gomock.Any(), integrationID, "opt-1").
				Return(new("http://1.2.3.4:80"), nil, nil)
			provider.integrationCommands = integrationCmds

			result, err := provider.buildIntegrationRoute(ctx, r, host.FeatureSet{})
			assert.NoError(t, err)
			assert.Contains(t, result, `proxy_pass "http://1.2.3.4:80/v1/resource";`)
		})

		t.Run("returns error when integration option not found", func(t *testing.T) {
			r := &host.Route{
				Integration: &host.RouteIntegrationConfig{},
			}
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			integrationCmds := integration.NewMockedCommands(ctrl)
			integrationCmds.EXPECT().
				GetOptionURL(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, nil, nil)
			provider.integrationCommands = integrationCmds
			_, err := provider.buildIntegrationRoute(ctx, r, host.FeatureSet{})
			assert.Error(t, err)
			var coreErr *coreerror.CoreError
			assert.ErrorAs(t, err, &coreErr)
			assert.Equal(t, i18n.K.CoreNginxCfgfilesOptionNotFound, coreErr.Message.Key)
		})

		t.Run("replaces http with https when UseHTTPS is true", func(t *testing.T) {
			integrationID := uuid.New()
			r := &host.Route{
				SourcePath: "/api",
				Integration: &host.RouteIntegrationConfig{
					IntegrationID: integrationID,
					OptionID:      "opt-1",
					UseHTTPS:      true,
				},
			}

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			integrationCmds := integration.NewMockedCommands(ctrl)
			integrationCmds.EXPECT().
				GetOptionURL(gomock.Any(), integrationID, "opt-1").
				Return(new("http://1.2.3.4:80"), nil, nil)
			provider.integrationCommands = integrationCmds

			result, err := provider.buildIntegrationRoute(ctx, r, host.FeatureSet{})
			assert.NoError(t, err)
			assert.Contains(t, result, `proxy_pass "https://1.2.3.4:80";`)
		})

		t.Run("generates grpc_pass for grpc protocol", func(t *testing.T) {
			integrationID := uuid.New()
			r := &host.Route{
				SourcePath: "/api",
				Protocol:   host.GRPCRouteProtocol,
				Integration: &host.RouteIntegrationConfig{
					IntegrationID: integrationID,
					OptionID:      "opt-1",
				},
			}

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			integrationCmds := integration.NewMockedCommands(ctrl)
			integrationCmds.EXPECT().
				GetOptionURL(gomock.Any(), integrationID, "opt-1").
				Return(new("http://1.2.3.4:80"), nil, nil)
			provider.integrationCommands = integrationCmds

			result, err := provider.buildIntegrationRoute(ctx, r, host.FeatureSet{})
			assert.NoError(t, err)
			assert.Contains(t, result, `grpc_pass "grpc://1.2.3.4:80";`)
		})

		t.Run("generates grpcs_pass for grpc protocol with UseHTTPS", func(t *testing.T) {
			integrationID := uuid.New()
			r := &host.Route{
				SourcePath: "/api",
				Protocol:   host.GRPCRouteProtocol,
				Integration: &host.RouteIntegrationConfig{
					IntegrationID: integrationID,
					OptionID:      "opt-1",
					UseHTTPS:      true,
				},
			}

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			integrationCmds := integration.NewMockedCommands(ctrl)
			integrationCmds.EXPECT().
				GetOptionURL(gomock.Any(), integrationID, "opt-1").
				Return(new("http://1.2.3.4:80"), nil, nil)
			provider.integrationCommands = integrationCmds

			result, err := provider.buildIntegrationRoute(ctx, r, host.FeatureSet{})
			assert.NoError(t, err)
			assert.Contains(t, result, `grpc_pass "grpcs://1.2.3.4:80";`)
		})
	})

	t.Run("BuildExecuteCodeRoute", func(t *testing.T) {
		provider := &hostConfigurationProvider{}
		ctx := newProviderContext(t)
		h := &host.Host{ID: uuid.New()}

		t.Run("generates javascript route config", func(t *testing.T) {
			r := &host.Route{
				Priority:   1,
				SourcePath: "/js",
				SourceCode: &host.RouteSourceCode{
					Language:     host.JavascriptCodeLanguage,
					MainFunction: new("handler"),
				},
			}
			result, err := provider.buildExecuteCodeRoute(ctx, h, r)
			assert.NoError(t, err)
			assert.Contains(
				t,
				result,
				fmt.Sprintf("js_import route_1 from \"/etc/nginx/host-%s-route-1.js\";", h.ID),
			)
			assert.Contains(t, result, `js_content "route_1.handler";`)
		})

		t.Run("generates lua route config", func(t *testing.T) {
			r := &host.Route{
				SourcePath: "/lua",
				SourceCode: &host.RouteSourceCode{
					Language: host.LuaCodeLanguage,
					Contents: "ngx.say('hello')",
				},
			}
			result, err := provider.buildExecuteCodeRoute(ctx, h, r)
			assert.NoError(t, err)
			assert.Contains(t, result, "content_by_lua_block")
			assert.Contains(t, result, "ngx.say('hello')")
		})

		t.Run("returns error for invalid language", func(t *testing.T) {
			r := &host.Route{
				SourceCode: &host.RouteSourceCode{
					Language: "FORTRAN",
				},
			}
			_, err := provider.buildExecuteCodeRoute(ctx, h, r)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "invalid language")
		})
	})

	t.Run("BuildStaticResponseRoute", func(t *testing.T) {
		provider := &hostConfigurationProvider{}
		ctx := newProviderContext(t)
		h := &host.Host{ID: uuid.New()}

		t.Run("generates static response route config", func(t *testing.T) {
			r := &host.Route{
				Priority:   2,
				SourcePath: "/static",
				Response: &host.RouteStaticResponse{
					StatusCode: 200,
					Headers: map[string]string{
						"Content-Type": "application/json",
					},
				},
			}
			result := provider.buildStaticResponseRoute(ctx, h, r)
			assert.Contains(t, result, "location @route_2/static_payload {")
			assert.Contains(t, result, "add_header \"Content-Type\" \"application/json\" always;")
			assert.Contains(
				t,
				result,
				"try_files \"/host-"+h.ID.String()+"-route-2.payload\" =200;",
			)
		})
	})

	t.Run("BuildRouteFeatures", func(t *testing.T) {
		provider := &hostConfigurationProvider{}

		t.Run("returns websocket config when enabled", func(t *testing.T) {
			features := host.FeatureSet{
				WebsocketSupport: true,
			}
			result := provider.buildRouteFeatures(features, host.HTTP11RouteProtocol)
			assert.Contains(t, result, "proxy_set_header Upgrade $http_upgrade;")
			assert.Contains(t, result, "proxy_set_header Connection \"upgrade\";")
		})

		t.Run("returns empty string when disabled", func(t *testing.T) {
			features := host.FeatureSet{
				WebsocketSupport: false,
			}
			assert.Equal(t, "", provider.buildRouteFeatures(features, host.HTTP11RouteProtocol))
		})
	})

	t.Run("BuildRouteSettings", func(t *testing.T) {
		provider := &hostConfigurationProvider{}
		ctx := newProviderContext(t)

		t.Run("includes forward headers when enabled", func(t *testing.T) {
			r := &host.Route{
				Settings: host.RouteSettings{
					IncludeForwardHeaders: true,
				},
			}
			result := provider.buildRouteSettings(ctx, r)
			assert.Contains(
				t,
				result,
				"proxy_set_header x-forwarded-for $proxy_add_x_forwarded_for;",
			)
			assert.Contains(t, result, "proxy_set_header x-real-ip $remote_addr;")
		})

		t.Run("includes custom configuration", func(t *testing.T) {
			r := &host.Route{
				Settings: host.RouteSettings{
					Custom: new("proxy_buffer_size 16k;"),
				},
			}
			result := provider.buildRouteSettings(ctx, r)
			assert.Contains(t, result, "proxy_buffer_size 16k;")
		})

		t.Run("includes access list when present", func(t *testing.T) {
			id := uuid.New()
			r := &host.Route{
				AccessListID: &id,
			}
			result := provider.buildRouteSettings(ctx, r)
			assert.Contains(
				t,
				result,
				fmt.Sprintf("include \"/etc/nginx/access-list-%s.conf\";", id),
			)
		})

		t.Run(
			"includes proxy_ssl_server_name on when ProxySSLServerName is true",
			func(t *testing.T) {
				r := &host.Route{
					Settings: host.RouteSettings{
						ProxySSLServerName: true,
					},
				}
				result := provider.buildRouteSettings(ctx, r)
				assert.Contains(t, result, "proxy_ssl_server_name on;")
			},
		)

		t.Run(
			"doesn't includes proxy_ssl_server_name when ProxySSLServerName is false",
			func(t *testing.T) {
				r := &host.Route{
					Settings: host.RouteSettings{
						ProxySSLServerName: false,
					},
				}
				result := provider.buildRouteSettings(ctx, r)
				assert.NotContains(t, result, "proxy_ssl_server_name")
			},
		)

		t.Run("includes proxy_ssl_verify off when IgnoreSSLErrors is true", func(t *testing.T) {
			r := &host.Route{
				Settings: host.RouteSettings{
					IgnoreSSLErrors: true,
				},
			}
			result := provider.buildRouteSettings(ctx, r)
			assert.Contains(t, result, "proxy_ssl_verify off;")
		})

		t.Run("does not include proxy_ssl_verify by default", func(t *testing.T) {
			r := &host.Route{
				Settings: host.RouteSettings{
					IgnoreSSLErrors: false,
				},
			}
			result := provider.buildRouteSettings(ctx, r)
			assert.NotContains(t, result, "proxy_ssl_verify")
		})
	})

	t.Run("BuildBinding", func(t *testing.T) {
		provider := &hostConfigurationProvider{}
		ctx := newProviderContext(t)
		ctx.Cfg = newSettings()
		h := &host.Host{ID: uuid.New()}
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		t.Run("generates HTTP binding", func(t *testing.T) {
			b := &binding.Binding{
				Type: binding.HTTPBindingType,
				IP:   "127.0.0.1",
				Port: 8080,
			}
			result, err := provider.buildBinding(
				ctx,
				h,
				b,
				[]string{},
				"server_name example.com;",
				"",
				"",
				"",
			)
			assert.NoError(t, err)
			assert.Contains(t, result, `listen "127.0.0.1:8080" ;`)
		})

		t.Run("generates HTTPS binding", func(t *testing.T) {
			certID := uuid.New()
			b := &binding.Binding{
				Type:          binding.HTTPSBindingType,
				IP:            "0.0.0.0",
				Port:          443,
				CertificateID: &certID,
			}
			result, err := provider.buildBinding(
				ctx,
				h,
				b,
				[]string{},
				"server_name example.com;",
				"",
				"",
				"",
			)
			assert.NoError(t, err)
			assert.Contains(t, result, `listen "0.0.0.0:443" ssl ;`)
			assert.Contains(
				t,
				result,
				fmt.Sprintf("ssl_certificate \"/etc/nginx/certificate-%s.pem\";", certID),
			)
		})

		t.Run("includes HTTP to HTTPS redirect in HTTP binding", func(t *testing.T) {
			b := &binding.Binding{Type: binding.HTTPBindingType}
			redirect := "return 301 https://$server_name$request_uri;"
			result, err := provider.buildBinding(ctx, h, b, []string{}, "", redirect, "", "")
			assert.NoError(t, err)
			assert.Contains(t, result, redirect)
		})

		t.Run("includes HTTP2 in HTTPS binding", func(t *testing.T) {
			b := &binding.Binding{
				Type:          binding.HTTPSBindingType,
				CertificateID: new(uuid.New()),
			}
			result, err := provider.buildBinding(ctx, h, b, []string{}, "", "", "http2 on;", "")
			assert.NoError(t, err)
			assert.Contains(t, result, "http2 on;")
		})

		t.Run("returns error for invalid binding type", func(t *testing.T) {
			b := &binding.Binding{Type: "INVALID"}
			_, err := provider.buildBinding(ctx, h, b, []string{}, "", "", "", "")
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "invalid binding type")
		})
	})

	t.Run("BuildRoute", func(t *testing.T) {
		provider := &hostConfigurationProvider{}
		ctx := newProviderContext(t)
		h := &host.Host{}

		t.Run("returns error for invalid route type", func(t *testing.T) {
			r := &host.Route{Type: "INVALID"}
			_, err := provider.buildRoute(ctx, h, r)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "invalid route type")
		})
	})

	t.Run("BuildProxyRoute", func(t *testing.T) {
		provider := &hostConfigurationProvider{}
		ctx := newProviderContext(t)

		t.Run("emits proxy_http_version 1 for HTTP_1_0 protocol", func(t *testing.T) {
			r := &host.Route{
				SourcePath: "/",
				Protocol:   host.HTTP10RouteProtocol,
				TargetURI:  new("http://backend:8080"),
			}
			result := provider.buildProxyRoute(ctx, r, host.FeatureSet{})
			assert.Contains(t, result, "proxy_http_version 1.0;")
			assert.Contains(t, result, `proxy_pass "http://backend:8080";`)
		})

		t.Run("emits proxy_http_version 1.1 by default", func(t *testing.T) {
			r := &host.Route{
				SourcePath: "/",
				TargetURI:  new("http://backend:8080"),
			}
			result := provider.buildProxyRoute(ctx, r, host.FeatureSet{})
			assert.Contains(t, result, "proxy_http_version 1.1;")
		})
	})

	t.Run("BuildCacheConfig", func(t *testing.T) {
		provider := &hostConfigurationProvider{}
		cacheID := uuid.New()
		c := newCache()
		c.ID = cacheID
		c.MinimumUsesBeforeCaching = 2
		c.BackgroundUpdate = true
		c.Revalidate = true
		c.Durations = []cache.Duration{
			{
				StatusCodes:      []string{"200", "302"},
				ValidTimeSeconds: 600,
			},
		}
		c.AllowedMethods = []cache.Method{
			cache.GetMethod,
			cache.HeadMethod,
		}
		c.IgnoreUpstreamCacheHeaders = true
		c.CacheStatusResponseHeaderEnabled = true
		c.UseStale = []cache.UseStaleOption{
			cache.ErrorUseStale,
			cache.TimeoutUseStale,
		}
		c.ConcurrencyLock = cache.ConcurrencyLock{
			Enabled:        true,
			TimeoutSeconds: new(5),
			AgeSeconds:     new(10),
		}
		c.BypassRules = []string{"$cookie_nocache"}
		c.NoCacheRules = []string{"$arg_nocache"}
		c.FileExtensions = []string{"jpg", "png"}

		caches := []cache.Cache{c}

		t.Run("generates comprehensive cache config", func(t *testing.T) {
			result := provider.buildCacheConfig(caches, &cacheID)
			cacheIDNoDashes := strings.ReplaceAll(cacheID.String(), "-", "")
			assert.Contains(t, result, fmt.Sprintf(`proxy_cache "cache_%s";`, cacheIDNoDashes))
			assert.Contains(t, result, "proxy_cache_min_uses 2;")
			assert.Contains(t, result, "proxy_cache_background_update on;")
			assert.Contains(t, result, "proxy_cache_revalidate on;")
			assert.Contains(t, result, `proxy_cache_valid "200" "302" 600s;`)
			assert.Contains(t, result, `proxy_cache_methods "get" "head";`)
			assert.Contains(t, result, "proxy_ignore_headers Cache-Control Expires;")
			assert.Contains(t, result, "add_header X-Cache-Status $upstream_cache_status;")
			assert.Contains(t, result, `proxy_cache_use_stale "error" "timeout";`)
			assert.Contains(t, result, "proxy_cache_lock on;")
			assert.Contains(t, result, "proxy_cache_lock_timeout 5s;")
			assert.Contains(t, result, "proxy_cache_lock_age 10s;")
			assert.Contains(t, result, `proxy_cache_bypass "$cookie_nocache";`)
			assert.Contains(t, result, `proxy_no_cache "$arg_nocache";`)
			assert.Contains(t, result, "if ($uri !~* \"\\\\.(jpg|png)$\")")
		})

		t.Run("returns empty string when cache not found", func(t *testing.T) {
			result := provider.buildCacheConfig(caches, new(uuid.New()))
			assert.Equal(t, "", result)
		})

		t.Run("returns empty string when cacheID is nil", func(t *testing.T) {
			result := provider.buildCacheConfig(caches, nil)
			assert.Equal(t, "", result)
		})
	})

	t.Run("BuildStaticFilesRoute", func(t *testing.T) {
		provider := &hostConfigurationProvider{
			pathValidator: pathvalidator.New(configuration.New()),
		}
		ctx := newProviderContext(t)

		t.Run("generates static files config", func(t *testing.T) {
			r := &host.Route{
				SourcePath: "/static",
				TargetURI:  new("/var/www/static"),
				Settings: host.RouteSettings{
					DirectoryListingEnabled: true,
				},
			}
			result, err := provider.buildStaticFilesRoute(ctx, r)
			assert.NoError(t, err)
			assert.Contains(t, result, `location "/static/" {`)
			assert.Contains(t, result, "root \"/var/www/static\";")
			assert.Contains(t, result, "autoindex on;")

			if !runtime.IsWindows() {
				assert.Contains(t, result, "disable_symlinks on;")
			}
		})

		t.Run("generates static files config with index file", func(t *testing.T) {
			r := &host.Route{
				SourcePath: "/static",
				TargetURI:  new("/var/www/static"),
				Settings: host.RouteSettings{
					IndexFile: new("home.html"),
				},
			}
			result, err := provider.buildStaticFilesRoute(ctx, r)
			assert.NoError(t, err)
			assert.Contains(t, result, "index \"home.html\";")
		})

		t.Run("uses cleaned target uri", func(t *testing.T) {
			r := &host.Route{
				SourcePath: "/static",
				TargetURI:  new("/var/www/./site "),
			}
			result, err := provider.buildStaticFilesRoute(ctx, r)
			assert.NoError(t, err)
			assert.Contains(t, result, "root \"/var/www/site\";")
		})

		t.Run("returns error when target uri is not allowed", func(t *testing.T) {
			r := &host.Route{
				SourcePath: "/static",
				TargetURI:  new("/tmp/nginx-ignition/data/site"),
			}
			result, err := provider.buildStaticFilesRoute(ctx, r)
			assert.Error(t, err)
			assert.Empty(t, result)
		})

		t.Run("returns error when target uri contains nginx variable", func(t *testing.T) {
			r := &host.Route{
				SourcePath: "/static",
				TargetURI:  new("/var/www/$arg_dir/site"),
			}
			result, err := provider.buildStaticFilesRoute(ctx, r)
			assert.Error(t, err)
			assert.Empty(t, result)
		})
	})
}
