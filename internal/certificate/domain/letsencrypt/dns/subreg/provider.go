package subreg

import (
	"context"
	"strings"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/providers/dns/subreg"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/coreerror"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/dynamicfields"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/certificate/domain/letsencrypt/dns"
)

//nolint:gosec
const (
	tokenFieldID    = "subregToken"
	loginFieldID    = "subregLogin"
	passwordFieldID = "subregPassword"
)

type Provider struct{}

func (p *Provider) ID() string {
	return "SUBREG"
}

func (p *Provider) Name(ctx context.Context) *i18n.Message {
	return i18n.M(ctx, i18n.K.CertificateLetsencryptDnsSubregName)
}

func (p *Provider) DynamicFields(ctx context.Context) []dynamicfields.DynamicField {
	return dns.LinkedToProvider(p.ID(), []dynamicfields.DynamicField{
		{
			ID:          tokenFieldID,
			Description: i18n.M(ctx, i18n.K.CertificateLetsencryptDnsSubregToken),
			HelpText:    i18n.M(ctx, i18n.K.CertificateLetsencryptDnsSubregTokenHelp),
			Required:    false,
			Sensitive:   true,
			Type:        dynamicfields.SingleLineTextType,
		},
		{
			ID:          loginFieldID,
			Description: i18n.M(ctx, i18n.K.CertificateLetsencryptDnsSubregLogin),
			Required:    false,
			Type:        dynamicfields.SingleLineTextType,
		},
		{
			ID:          passwordFieldID,
			Description: i18n.M(ctx, i18n.K.CertificateLetsencryptDnsSubregPassword),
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

	cfg := subreg.NewDefaultConfig()
	cfg.Token = strings.TrimSpace(token)
	cfg.Login = strings.TrimSpace(login)
	cfg.Password = strings.TrimSpace(password)
	cfg.TTL = dns.TTL
	cfg.PropagationTimeout = dns.PropagationTimeout
	cfg.PollingInterval = dns.PollingInterval

	return subreg.NewDNSProviderConfig(cfg)
}

func validateCredentials(ctx context.Context, token, login, password string) error {
	hasToken := strings.TrimSpace(token) != ""
	hasLogin := strings.TrimSpace(login) != ""
	hasPassword := strings.TrimSpace(password) != ""

	if hasToken && (hasLogin || hasPassword) {
		return coreerror.New(
			i18n.M(ctx, i18n.K.CertificateLetsencryptDnsSubregErrorConflictingCredentials),
			true,
		)
	}

	if !hasToken && (!hasLogin || !hasPassword) {
		return coreerror.New(
			i18n.M(ctx, i18n.K.CertificateLetsencryptDnsSubregErrorMissingCredentials),
			true,
		)
	}

	return nil
}
