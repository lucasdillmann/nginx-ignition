package edgecdnx

import (
	"context"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/providers/dns/edgecdnx"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/dynamicfields"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/certificate/domain/letsencrypt/dns"
)

//nolint:gosec
const (
	apiKeyFieldID    = "edgeCdnxApiKey"
	projectIDFieldID = "edgeCdnxProjectId"
	apiURLFieldID    = "edgeCdnxApiUrl"
)

type Provider struct{}

func (p *Provider) ID() string {
	return "EDGE_CDN_X"
}

func (p *Provider) Name(ctx context.Context) *i18n.Message {
	return i18n.M(ctx, i18n.K.CertificateLetsencryptDnsEdgecdnxName)
}

func (p *Provider) DynamicFields(ctx context.Context) []dynamicfields.DynamicField {
	return dns.LinkedToProvider(p.ID(), []dynamicfields.DynamicField{
		{
			ID:          apiKeyFieldID,
			Description: i18n.M(ctx, i18n.K.CertificateLetsencryptDnsEdgecdnxApiKey),
			Required:    true,
			Sensitive:   true,
			Type:        dynamicfields.SingleLineTextType,
		},
		{
			ID:          projectIDFieldID,
			Description: i18n.M(ctx, i18n.K.CertificateLetsencryptDnsEdgecdnxProjectId),
			Required:    true,
			Type:        dynamicfields.SingleLineTextType,
		},
		{
			ID:          apiURLFieldID,
			Description: i18n.M(ctx, i18n.K.CertificateLetsencryptDnsEdgecdnxApiUrl),
			Required:    false,
			Type:        dynamicfields.SingleLineTextType,
		},
	})
}

func (p *Provider) ChallengeProvider(
	_ context.Context,
	_ []string,
	parameters map[string]any,
) (challenge.Provider, error) {
	apiKey, _ := parameters[apiKeyFieldID].(string)
	projectID, _ := parameters[projectIDFieldID].(string)
	apiURL, _ := parameters[apiURLFieldID].(string)

	cfg := edgecdnx.NewDefaultConfig()
	cfg.APIKey = apiKey
	cfg.ProjectID = projectID
	cfg.APIURL = apiURL
	cfg.TTL = dns.TTL
	cfg.PropagationTimeout = dns.PropagationTimeout
	cfg.PollingInterval = dns.PollingInterval

	return edgecdnx.NewDNSProviderConfig(cfg)
}
