package cloudruevolution

import (
	"context"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/providers/dns/cloudruevolution"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/dynamicfields"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/certificate/domain/letsencrypt/dns"
)

//nolint:gosec
const (
	keyIDFieldID     = "cloudRuevolutionKeyId"
	secretFieldID    = "cloudRuevolutionSecret"
	projectIDFieldID = "cloudRuevolutionProjectId"
)

type Provider struct{}

func (p *Provider) ID() string {
	return "CLOUD_RU_EVOLUTION"
}

func (p *Provider) Name(ctx context.Context) *i18n.Message {
	return i18n.M(ctx, i18n.K.CertificateLetsencryptDnsCloudruevolutionName)
}

func (p *Provider) DynamicFields(ctx context.Context) []dynamicfields.DynamicField {
	return dns.LinkedToProvider(p.ID(), []dynamicfields.DynamicField{
		{
			ID:          keyIDFieldID,
			Description: i18n.M(ctx, i18n.K.CertificateLetsencryptDnsCloudruevolutionKeyId),
			Required:    true,
			Sensitive:   true,
			Type:        dynamicfields.SingleLineTextType,
		},
		{
			ID:          secretFieldID,
			Description: i18n.M(ctx, i18n.K.CertificateLetsencryptDnsCloudruevolutionSecret),
			Required:    true,
			Sensitive:   true,
			Type:        dynamicfields.SingleLineTextType,
		},
		{
			ID:          projectIDFieldID,
			Description: i18n.M(ctx, i18n.K.CertificateLetsencryptDnsCloudruevolutionProjectId),
			Required:    true,
			Type:        dynamicfields.SingleLineTextType,
		},
	})
}

func (p *Provider) ChallengeProvider(
	_ context.Context,
	_ []string,
	parameters map[string]any,
) (challenge.Provider, error) {
	keyID, _ := parameters[keyIDFieldID].(string)
	secret, _ := parameters[secretFieldID].(string)
	projectID, _ := parameters[projectIDFieldID].(string)

	cfg := cloudruevolution.NewDefaultConfig()
	cfg.KeyID = keyID
	cfg.Secret = secret
	cfg.ProjectID = projectID
	cfg.TTL = dns.TTL
	cfg.PropagationTimeout = dns.PropagationTimeout
	cfg.PollingInterval = dns.PollingInterval

	return cloudruevolution.NewDNSProviderConfig(cfg)
}
