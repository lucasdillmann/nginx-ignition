package provider

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/coreerror"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/stream"
)

func Test_streamProvider(t *testing.T) {
	t.Run("Provide", func(t *testing.T) {
		provider := newTestStreamProvider()
		id := uuid.New()
		s := newStream()
		s.ID = id

		ctx := newProviderContext(t)
		ctx.SupportedFeatures.StreamType = StaticSupportType
		ctx.Streams = []stream.Stream{s}

		files, err := provider.Provide(ctx)
		assert.NoError(t, err)
		assert.Len(t, files, 1)
		assert.Equal(t, fmt.Sprintf("stream-%s.conf", id), files[0].Name)

		t.Run("returns error when streams present but not supported", func(t *testing.T) {
			ctx.SupportedFeatures.StreamType = NoneSupportType
			_, err := provider.Provide(ctx)
			assert.Error(t, err)
			var coreErr *coreerror.CoreError
			assert.ErrorAs(t, err, &coreErr)
			assert.Equal(t, i18n.K.CoreNginxCfgfilesStreamNotEnabled, coreErr.Message.Key)
		})

		t.Run("returns error for saved stream with protected socket path", func(t *testing.T) {
			s := newStream()
			s.Binding.Protocol = stream.SocketProtocol
			s.Binding.Port = nil
			s.Binding.Address = "/tmp/nginx-ignition/data/binding.sock"
			s.DefaultBackend.Address = stream.Address{
				Protocol: stream.SocketProtocol,
				Address:  "/tmp/nginx-ignition/nginx/backend.sock",
			}
			streamCtx := newProviderContext(t)
			streamCtx.SupportedFeatures.StreamType = StaticSupportType
			streamCtx.Streams = []stream.Stream{s}

			_, err := provider.Provide(streamCtx)
			assert.Error(t, err)
			var coreErr *coreerror.CoreError
			assert.ErrorAs(t, err, &coreErr)
			assert.Equal(t, i18n.K.CoreCommonPathNotAllowed, coreErr.Message.Key)
		})

		t.Run("returns error for unknown stream type", func(t *testing.T) {
			ctx.SupportedFeatures.StreamType = StaticSupportType
			ctx.Streams[0].Type = "UNKNOWN"
			_, err := provider.Provide(ctx)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "unknown stream type")
		})
	})

	t.Run("BuildBinding", func(t *testing.T) {
		provider := newTestStreamProvider()
		ctx := newProviderContext(t)

		t.Run("TCP binding with all flags", func(t *testing.T) {
			s := &stream.Stream{
				Binding: stream.Address{
					Protocol: stream.TCPProtocol,
					Address:  "0.0.0.0",
					Port:     new(80),
				},
				FeatureSet: stream.FeatureSet{
					UseProxyProtocol: true,
					TCPDeferred:      true,
					TCPKeepAlive:     true,
					TCPNoDelay:       true,
				},
			}

			result, err := provider.buildBinding(ctx, s)
			assert.NoError(t, err)
			assert.Equal(
				t,
				`listen "0.0.0.0:80" proxy_protocol deferred so_keepalive=on reuseport;`,
				*result,
			)
		})

		t.Run("UDP binding", func(t *testing.T) {
			s := &stream.Stream{
				Binding: stream.Address{
					Protocol: stream.UDPProtocol,
					Address:  "127.0.0.1",
					Port:     new(53),
				},
			}

			result, err := provider.buildBinding(ctx, s)
			assert.NoError(t, err)
			assert.Equal(t, `listen "127.0.0.1:53" udp reuseport;`, *result)
		})

		t.Run("Unix socket binding", func(t *testing.T) {
			s := &stream.Stream{
				Binding: stream.Address{
					Protocol: stream.SocketProtocol,
					Address:  "/tmp/nginx.sock",
				},
			}

			result, err := provider.buildBinding(ctx, s)
			assert.NoError(t, err)
			assert.Equal(t, `listen "unix:/tmp/nginx.sock" reuseport;`, *result)
		})

		t.Run("returns error for protected Unix socket binding", func(t *testing.T) {
			s := &stream.Stream{
				Binding: stream.Address{
					Protocol: stream.SocketProtocol,
					Address:  "/tmp/nginx-ignition/data/nginx.sock",
				},
			}

			result, err := provider.buildBinding(ctx, s)
			assert.Error(t, err)
			assert.Nil(t, result)
			var coreErr *coreerror.CoreError
			assert.ErrorAs(t, err, &coreErr)
			assert.Equal(t, i18n.K.CoreCommonPathNotAllowed, coreErr.Message.Key)
		})

		t.Run("returns error for unknown protocol", func(t *testing.T) {
			s := &stream.Stream{
				Binding: stream.Address{
					Protocol: "GOPHER",
				},
			}
			_, err := provider.buildBinding(ctx, s)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "unknown binding protocol")
		})
	})

	t.Run("BuildUpstream", func(t *testing.T) {
		provider := newTestStreamProvider()
		ctx := newProviderContext(t)

		t.Run("generates upstream with circuit breaker and weight", func(t *testing.T) {
			backends := []stream.Backend{
				{
					Address: stream.Address{
						Protocol: stream.TCPProtocol,
						Address:  "10.0.0.1",
						Port:     new(8080),
					},
					Weight: new(5),
					CircuitBreaker: &stream.CircuitBreaker{
						MaxFailures: 3,
						OpenSeconds: 30,
					},
				},
				{
					Address: stream.Address{
						Protocol: stream.SocketProtocol,
						Address:  "/var/run/backend.sock",
					},
				},
			}

			result, err := provider.buildUpstream(ctx, backends, "test_upstream")
			assert.NoError(t, err)
			assert.Contains(t, *result, `upstream "test_upstream" {`)
			assert.Contains(
				t,
				*result,
				`server "10.0.0.1:8080" weight=5 max_fails=3 fail_timeout=30s;`,
			)
			assert.Contains(t, *result, `server "unix:/var/run/backend.sock";`)
		})

		t.Run("returns error for protected Unix socket backend", func(t *testing.T) {
			backends := []stream.Backend{
				{
					Address: stream.Address{
						Protocol: stream.SocketProtocol,
						Address:  "/tmp/nginx-ignition/nginx/backend.sock",
					},
				},
			}
			result, err := provider.buildUpstream(ctx, backends, "test_upstream")
			assert.Error(t, err)
			assert.Nil(t, result)
			var coreErr *coreerror.CoreError
			assert.ErrorAs(t, err, &coreErr)
			assert.Equal(t, i18n.K.CoreCommonPathNotAllowed, coreErr.Message.Key)
		})

		t.Run("returns error for unknown backend protocol", func(t *testing.T) {
			backends := []stream.Backend{
				{
					Address: stream.Address{Protocol: "GOPHER"},
				},
			}
			_, err := provider.buildUpstream(ctx, backends, "test")
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "unknown backend protocol")
		})
	})

	t.Run("BuildRoutedStream", func(t *testing.T) {
		provider := newTestStreamProvider()
		id := uuid.New()
		idStr := nginxID(&stream.Stream{ID: id})

		t.Run("generates SNI routing configuration", func(t *testing.T) {
			ctx := newProviderContext(t)
			ctx.SupportedFeatures.TLSSNI = StaticSupportType
			s := &stream.Stream{
				ID:   id,
				Type: stream.SNIRouterType,
				Binding: stream.Address{
					Protocol: stream.TCPProtocol,
					Address:  "0.0.0.0",
					Port:     new(443),
				},
				DefaultBackend: stream.Backend{
					Address: stream.Address{
						Protocol: stream.TCPProtocol,
						Address:  "127.0.0.1",
						Port:     new(8443),
					},
				},
				Routes: []stream.Route{
					{
						DomainNames: []string{"example.com"},
						Backends: []stream.Backend{
							{
								Address: stream.Address{
									Protocol: stream.TCPProtocol,
									Address:  "10.0.0.1",
									Port:     new(443),
								},
							},
						},
					},
				},
			}

			result, err := provider.buildRoutedStream(ctx, s)
			assert.NoError(t, err)
			assert.Contains(
				t,
				*result,
				fmt.Sprintf(`map $ssl_preread_server_name "$stream_%s_router" {`, idStr),
			)
			assert.Contains(t, *result, fmt.Sprintf(`"example.com" "stream_%s_route_0";`, idStr))
			assert.Contains(t, *result, fmt.Sprintf(`default "stream_%s_default";`, idStr))
			assert.Contains(t, *result, "ssl_preread on;")
			assert.Contains(t, *result, fmt.Sprintf(`proxy_pass "$stream_%s_router";`, idStr))
		})

		t.Run("returns error when TLSSNI not supported", func(t *testing.T) {
			ctx := newProviderContext(t)
			ctx.SupportedFeatures.TLSSNI = NoneSupportType
			s := &stream.Stream{Type: stream.SNIRouterType}
			_, err := provider.buildRoutedStream(ctx, s)
			assert.Error(t, err)
			var coreErr *coreerror.CoreError
			assert.ErrorAs(t, err, &coreErr)
			assert.Equal(t, i18n.K.CoreNginxCfgfilesStreamSniNotEnabled, coreErr.Message.Key)
		})
	})
}
