package regtons

import (
	"context"
	"strings"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/providers/dns/regtons"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/coreerror"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/dynamicfields"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/certificate/domain/letsencrypt/dns"
)

//nolint:gosec
const (
	tokenFieldID    = "regtonsToken"
	loginFieldID    = "regtonsLogin"
	passwordFieldID = "regtonsPassword"
)

type Provider struct{}

func (p *Provider) ID() string {
	return "REGTONS"
}

func (p *Provider) Name(ctx context.Context) *i18n.Message {
	return i18n.M(ctx, i18n.K.CertificateLetsencryptDnsRegtonsName)
}

func (p *Provider) DynamicFields(ctx context.Context) []dynamicfields.DynamicField {
	return dns.LinkedToProvider(p.ID(), []dynamicfields.DynamicField{
		{
			ID:          tokenFieldID,
			Description: i18n.M(ctx, i18n.K.CertificateLetsencryptDnsRegtonsToken),
			HelpText:    i18n.M(ctx, i18n.K.CertificateLetsencryptDnsRegtonsTokenHelp),
			Required:    false,
			Sensitive:   true,
			Type:        dynamicfields.SingleLineTextType,
		},
		{
			ID:          loginFieldID,
			Description: i18n.M(ctx, i18n.K.CertificateLetsencryptDnsRegtonsLogin),
			Required:    false,
			Type:        dynamicfields.SingleLineTextType,
		},
		{
			ID:          passwordFieldID,
			Description: i18n.M(ctx, i18n.K.CertificateLetsencryptDnsRegtonsPassword),
			Required:    false,
			Sensitive:   true,
			Type:        dynamicfields.SingleLineTextType,
		},
	})
}

func (p *Provider) ChallengeProvider(
	ctx context.Context,
	_ []string,
	parameters map[string]any,
) (challenge.Provider, error) {
	token, _ := parameters[tokenFieldID].(string)
	login, _ := parameters[loginFieldID].(string)
	password, _ := parameters[passwordFieldID].(string)

	if err := validateCredentials(ctx, token, login, password); err != nil {
		return nil, err
	}

	cfg := regtons.NewDefaultConfig()
	cfg.Token = strings.TrimSpace(token)
	cfg.Login = strings.TrimSpace(login)
	cfg.Password = strings.TrimSpace(password)
	cfg.TTL = dns.TTL
	cfg.PropagationTimeout = dns.PropagationTimeout
	cfg.PollingInterval = dns.PollingInterval

	return regtons.NewDNSProviderConfig(cfg)
}

func validateCredentials(ctx context.Context, token, login, password string) error {
	hasToken := strings.TrimSpace(token) != ""
	hasLogin := strings.TrimSpace(login) != ""
	hasPassword := strings.TrimSpace(password) != ""

	if hasToken && (hasLogin || hasPassword) {
		return coreerror.New(
			i18n.M(ctx, i18n.K.CertificateLetsencryptDnsRegtonsErrorConflictingCredentials),
			true,
		)
	}

	if !hasToken && (!hasLogin || !hasPassword) {
		return coreerror.New(
			i18n.M(ctx, i18n.K.CertificateLetsencryptDnsRegtonsErrorMissingCredentials),
			true,
		)
	}

	return nil
}
