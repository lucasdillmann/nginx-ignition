package selfsigned

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"time"

	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/dynamicfields"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/certificate"
	"github.com/lucasdillmann/nginx-ignition/internal/certificate/core/validator"
)

type Provider struct {
	pathValidator *pathvalidator.Validator
}

func New(pathValidator *pathvalidator.Validator) *Provider {
	return &Provider{
		pathValidator: pathValidator,
	}
}

func (p *Provider) ID() string {
	return "SELF_SIGNED"
}

func (p *Provider) Name(ctx context.Context) *i18n.Message {
	return i18n.M(ctx, i18n.K.CertificateSelfsignedName)
}

func (p *Provider) DynamicFields(_ context.Context) []dynamicfields.DynamicField {
	return []dynamicfields.DynamicField{}
}

func (p *Provider) Priority() int {
	return 4
}

func (p *Provider) Issue(
	ctx context.Context,
	request *certificate.IssueRequest,
) (*certificate.Certificate, error) {
	if err := validator.Validate(ctx, p.pathValidator, request, validationRules{}); err != nil {
		return nil, err
	}

	certPEM, keyPEM, err := buildPEMs(request.DomainNames)
	if err != nil {
		return nil, err
	}

	cert := &certificate.Certificate{
		ID:                 uuid.New(),
		DomainNames:        request.DomainNames,
		ProviderID:         p.ID(),
		IssuedAt:           time.Now(),
		ValidFrom:          time.Now().Add(-1 * time.Hour),
		ValidUntil:         time.Now().Add(365 * 24 * time.Hour),
		RenewAfter:         new(time.Now().Add(335 * 24 * time.Hour)),
		PrivateKey:         *keyPEM,
		PublicKey:          *certPEM,
		CertificationChain: []string{},
		Parameters:         map[string]any{},
		Metadata:           nil,
	}

	return cert, nil
}

func (p *Provider) Renew(
	_ context.Context,
	current *certificate.Certificate,
) (*certificate.Certificate, error) {
	certPEM, keyPEM, err := buildPEMs(current.DomainNames)
	if err != nil {
		return nil, err
	}

	cert := &certificate.Certificate{
		ID:                 current.ID,
		DomainNames:        current.DomainNames,
		ProviderID:         p.ID(),
		IssuedAt:           time.Now(),
		ValidFrom:          time.Now().Add(-1 * time.Hour),
		ValidUntil:         time.Now().Add(365 * 24 * time.Hour),
		RenewAfter:         new(time.Now().Add(335 * 24 * time.Hour)),
		PrivateKey:         *keyPEM,
		PublicKey:          *certPEM,
		CertificationChain: []string{},
		Parameters:         current.Parameters,
		Metadata:           current.Metadata,
	}

	return cert, nil
}

func (p *Provider) IsDueToRenew(
	_ context.Context,
	existing *certificate.Certificate,
) (bool, error) {
	if existing.RenewAfter == nil {
		return false, nil
	}

	return !time.Now().Before(*existing.RenewAfter), nil
}

func buildPEMs(domainNames []string) (
	cert *string,
	key *string,
	err error,
) {
	factory, err := newFactory()
	if err != nil {
		return nil, nil, err
	}

	certData, keyData, err := factory.build(domainNames)
	if err != nil {
		return nil, nil, err
	}

	keyDER, err := x509.MarshalPKCS8PrivateKey(keyData)
	if err != nil {
		return nil, nil, err
	}

	certBase64 := base64.StdEncoding.EncodeToString(certData.Raw)
	keyBase64 := base64.StdEncoding.EncodeToString(keyDER)

	return &certBase64, &keyBase64, nil
}
