package host

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/validation"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/accesslist"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/binding"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/cache"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/certificate"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/integration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/vpn"
)

type validatorMocks struct {
	repository  *MockedRepository
	integration *integration.MockedCommands
	vpn         *vpn.MockedCommands
	accessList  *accesslist.MockedCommands
	cache       *cache.MockedCommands
	rateLimit   *ratelimit.MockedCommands
	binding     *binding.MockedCommands
	certificate *certificate.MockedCommands
}

func (m *validatorMocks) newValidator() *validator {
	return newValidator(
		m.repository,
		m.integration,
		m.vpn,
		m.accessList,
		m.cache,
		m.rateLimit,
		m.binding,
		m.certificate,
		newTestPathValidator(),
	)
}

func newTestPathValidator() *pathvalidator.Validator {
	return pathvalidator.New(configuration.New())
}

func newHost() *Host {
	return &Host{
		ID:          uuid.New(),
		Enabled:     true,
		DomainNames: []string{"example.com"},
		Bindings: []binding.Binding{
			{
				Type: binding.HTTPBindingType,
				IP:   "0.0.0.0",
				Port: 80,
			},
		},
		Routes: []Route{
			{
				ID:         uuid.New(),
				Enabled:    true,
				Priority:   0,
				SourcePath: "/",
				Type:       StaticResponseRouteType,
				Response: &RouteStaticResponse{
					StatusCode: 200,
					Payload:    new("OK"),
				},
			},
		},
		FeatureSet: FeatureSet{
			StatsEnabled: true,
		},
	}
}

func setupValidator(t *testing.T) (*validator, *validatorMocks) {
	ctrl := gomock.NewController(t)
	repo := NewMockedRepository(ctrl)
	integrationCmds := integration.NewMockedCommands(ctrl)
	vpnCmds := vpn.NewMockedCommands(ctrl)
	aclCmds := accesslist.NewMockedCommands(ctrl)
	cacheCmds := cache.NewMockedCommands(ctrl)
	rateLimitCmds := ratelimit.NewMockedCommands(ctrl)
	bindingCmds := binding.NewMockedCommands(ctrl)
	certCmds := certificate.NewMockedCommands(ctrl)

	mocks := &validatorMocks{
		repository:  repo,
		integration: integrationCmds,
		vpn:         vpnCmds,
		accessList:  aclCmds,
		cache:       cacheCmds,
		rateLimit:   rateLimitCmds,
		binding:     bindingCmds,
		certificate: certCmds,
	}

	return mocks.newValidator(), mocks
}

func assertViolations(t *testing.T, err error, msgs ...string) {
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
						allMsgs = append(allMsgs, fmt.Sprintf("'%s'", v.Message.String()))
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
