package stream

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/validation"
)

func Test_validator(t *testing.T) {
	validate := func(s *Stream) error {
		return newValidator(newTestPathValidator()).validate(t.Context(), s)
	}

	assertViolations := func(t *testing.T, err error, msgs ...string) {
		t.Helper()
		if assert.Error(t, err) {
			var consistencyErr *validation.ConsistencyError
			if assert.ErrorAs(t, err, &consistencyErr) {
				for _, msg := range msgs {
					found := false
					for _, v := range consistencyErr.Violations {
						if strings.Contains(v.Message.Key, msg) {
							found = true
							break
						}
					}
					if !found {
						allMsgs := make([]string, 0, len(consistencyErr.Violations))
						for _, v := range consistencyErr.Violations {
							allMsgs = append(allMsgs, fmt.Sprintf("'%s'", v.Message))
						}
						assert.Failf(
							t,
							"Violation not found",
							"Expected violation containing '%s', got: [%s]",
							msg,
							strings.Join(allMsgs, ", "),
						)
					}
				}
			} else {
				assert.Failf(
					t,
					"Unexpected error type",
					"Expected ConsistencyError, got %T: %v",
					err,
					err,
				)
			}
		}
	}

	t.Run("validate", func(t *testing.T) {
		t.Run("returns error when stream is nil", func(t *testing.T) {
			err := validate(nil)
			assertViolations(t, err, i18n.K.CoreStreamNilStream)
		})

		t.Run("valid stream passes", func(t *testing.T) {
			s := newStream()
			require.NoError(t, validate(s))
		})

		t.Run("validates name", func(t *testing.T) {
			s := newStream()
			s.Name = ""
			err := validate(s)
			assertViolations(t, err, i18n.K.CommonCannotBeEmpty)
		})

		t.Run("validates type", func(t *testing.T) {
			s := newStream()
			s.Type = "INVALID"
			err := validate(s)
			assertViolations(t, err, i18n.K.CommonInvalidValue)
		})

		t.Run("validates binding", func(t *testing.T) {
			t.Run("address required", func(t *testing.T) {
				s := newStream()
				s.Binding.Address = ""
				err := validate(s)
				assertViolations(t, err, i18n.K.CommonCannotBeEmpty)
			})

			t.Run("protocol required", func(t *testing.T) {
				s := newStream()
				s.Binding.Protocol = "INVALID"
				err := validate(s)
				assertViolations(t, err, i18n.K.CommonInvalidValue)
			})

			t.Run("port required for TCP/UDP", func(t *testing.T) {
				s := newStream()
				s.Binding.Protocol = TCPProtocol
				s.Binding.Port = nil
				err := validate(s)
				assertViolations(t, err, i18n.K.CoreStreamPortRequired)
			})

			t.Run("port range validation", func(t *testing.T) {
				s := newStream()
				s.Binding.Protocol = TCPProtocol
				s.Binding.Port = new(70000)
				err := validate(s)
				assertViolations(t, err, i18n.K.CommonBetweenValues)
			})

			t.Run("network address validation", func(t *testing.T) {
				for _, address := range []string{
					"127.0.0.1",
					"::1",
					"backend.example.com",
					"backend",
					"localhost",
				} {
					s := newStream()
					s.Binding.Address = address
					require.NoError(t, validate(s))
				}

				for _, address := range []string{
					"127.0.0.1:80",
					"127.0.0.1; } server { listen 20000; }",
					"backend name",
					"backend\\name",
				} {
					s := newStream()
					s.Binding.Address = address
					assertViolations(t, validate(s), i18n.K.CommonInvalidValue)
				}

				s := newStream()
				s.Binding.Address = ""
				assertViolations(t, validate(s), i18n.K.CommonCannotBeEmpty)
			})

			t.Run("socket protocol validation", func(t *testing.T) {
				s := newStream()
				s.Binding.Protocol = SocketProtocol
				s.Binding.Address = "invalid" // Missing /
				s.Binding.Port = new(80)      // Should be nil
				err := validate(s)
				assertViolations(
					t,
					err,
					i18n.K.CommonStartsWithSlashRequired,
					i18n.K.CoreStreamPortNotAllowedForSocket,
				)
			})

			t.Run("socket address cannot overlap protected paths", func(t *testing.T) {
				s := newStream()
				s.Binding.Protocol = SocketProtocol
				s.Binding.Address = "/srv/data/nginx.sock"
				s.Binding.Port = nil
				err := validate(s)
				assertViolations(t, err, i18n.K.CoreCommonPathNotAllowed)
			})
		})

		t.Run("validates default backend", func(t *testing.T) {
			t.Run("validates address", func(t *testing.T) {
				s := newStream()
				s.DefaultBackend.Address.Address = ""
				err := validate(s)
				assertViolations(t, err, i18n.K.CommonCannotBeEmpty)
			})

			t.Run("validates circuit breaker", func(t *testing.T) {
				s := newStream()
				s.DefaultBackend.CircuitBreaker = &CircuitBreaker{
					MaxFailures: 0,
					OpenSeconds: -1,
				}
				err := validate(s)
				assertViolations(
					t,
					err,
					i18n.K.CommonCannotBeZero,
					i18n.K.CommonCannotBeZero,
				)
			})

			t.Run("nil circuit breaker is valid", func(t *testing.T) {
				s := newStream()
				s.DefaultBackend.CircuitBreaker = nil
				require.NoError(t, validate(s))
			})
		})

		t.Run("validates routes", func(t *testing.T) {
			t.Run("skipped for SimpleType", func(t *testing.T) {
				s := newStream()
				s.Type = SimpleType
				s.Routes = nil
				require.NoError(t, validate(s))
			})

			t.Run("required for SNIRouterType", func(t *testing.T) {
				s := newStream()
				s.Type = SNIRouterType
				s.Routes = nil
				err := validate(s)
				assertViolations(t, err, i18n.K.CoreStreamRoutesRequiredForSni)
			})

			t.Run("validates route entries", func(t *testing.T) {
				s := newStream()
				s.Type = SNIRouterType
				s.Routes = []Route{
					{
						DomainNames: []string{},
						Backends:    []Backend{},
					},
				}
				err := validate(s)
				assertViolations(
					t,
					err,
					i18n.K.CoreStreamAtLeastOneDomain,
					i18n.K.CoreStreamAtLeastOneBackend,
				)
			})

			t.Run("validates domain names", func(t *testing.T) {
				s := newStream()
				s.Type = SNIRouterType
				s.Routes = []Route{
					{
						DomainNames: []string{""},
						Backends: []Backend{
							{
								Address: Address{
									Protocol: TCPProtocol,
									Address:  "127.0.0.1",
									Port:     new(80),
								},
							},
						},
					},
				}
				err := validate(s)
				assertViolations(t, err, i18n.K.CommonCannotBeEmpty)

				s.Routes[0].DomainNames[0] = "invalid_domain"
				err = validate(s)
				assertViolations(t, err, i18n.K.CommonInvalidDomainName)
			})

			t.Run("validates backends", func(t *testing.T) {
				s := newStream()
				s.Type = SNIRouterType
				s.Routes = []Route{
					{
						DomainNames: []string{"example.com"},
						Backends: []Backend{
							{Address: Address{Address: ""}},
						},
					},
				}
				err := validate(s)
				assertViolations(t, err, i18n.K.CommonCannotBeEmpty)
			})
		})

		t.Run("validates feature set", func(t *testing.T) {
			t.Run("allows TCP features for TCP protocol", func(t *testing.T) {
				s := newStream()
				s.Binding.Protocol = TCPProtocol
				s.FeatureSet = FeatureSet{
					TCPKeepAlive: true,
					TCPNoDelay:   true,
					TCPDeferred:  true,
				}
				require.NoError(t, validate(s))
			})

			t.Run("disallows TCP features for non-TCP protocol", func(t *testing.T) {
				s := newStream()
				s.Binding.Protocol = UDPProtocol
				s.FeatureSet = FeatureSet{
					TCPKeepAlive: true,
					TCPNoDelay:   true,
					TCPDeferred:  true,
				}
				err := validate(s)
				assertViolations(t, err,
					i18n.K.CoreStreamFeatureOnlyForTcp,
					i18n.K.CoreStreamFeatureOnlyForTcp,
					i18n.K.CoreStreamFeatureOnlyForTcp,
				)
			})
		})
	})

	t.Run("validateName", func(t *testing.T) {
		streamValidator := newValidator(newTestPathValidator())
		s := newStream()

		s.Name = strings.Repeat("a", 256)
		streamValidator.validateName(t.Context(), s)
		assert.Empty(t, streamValidator.delegate.Result())

		s.Name = "   "
		streamValidator.validateName(t.Context(), s)
		assert.Error(t, streamValidator.delegate.Result())
	})
}
