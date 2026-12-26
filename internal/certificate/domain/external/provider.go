package external

import (
	"context"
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

func newProvider(pathValidator *pathvalidator.Validator) *Provider {
	return &Provider{
		pathValidator: pathValidator,
	}
}

func (p *Provider) ID() string {
	return providerID
}

func (p *Provider) Name(ctx context.Context) *i18n.Message {
	return i18n.M(ctx, i18n.K.CertificateExternalName)
}

func (p *Provider) DynamicFields(ctx context.Context) []dynamicfields.DynamicField {
	return dynamicFields(ctx)
}

func (p *Provider) Priority() int {
	return 3
}

func (p *Provider) Issue(
	ctx context.Context,
	request *certificate.IssueRequest,
) (*certificate.Certificate, error) {
	fields := p.DynamicFields(ctx)
	if err := validator.Validate(
		ctx,
		p.pathValidator,
		request,
		&validationRules{fields},
	); err != nil {
		return nil, err
	}

	return loadCertificateFromParameters(
		ctx,
		request.Parameters,
		request.DomainNames,
		uuid.New(),
	)
}

func (p *Provider) Renew(
	ctx context.Context,
	existing *certificate.Certificate,
) (*certificate.Certificate, error) {
	fields := p.DynamicFields(ctx)
	renewRequest := &certificate.IssueRequest{
		Parameters:  existing.Parameters,
		ProviderID:  p.ID(),
		DomainNames: existing.DomainNames,
	}

	if err := validator.Validate(
		ctx,
		p.pathValidator,
		renewRequest,
		&validationRules{fields},
	); err != nil {
		return nil, err
	}

	return loadCertificateFromParameters(
		ctx,
		existing.Parameters,
		existing.DomainNames,
		existing.ID,
	)
}

func (p *Provider) IsDueToRenew(
	ctx context.Context,
	existing *certificate.Certificate,
) (bool, error) {
	if existing.RenewAfter != nil {
		return !time.Now().Before(*existing.RenewAfter), nil
	}

	publicPath, found := existing.Parameters[publicKeyPathFieldID].(string)
	if !found || publicPath == "" {
		return false, nil
	}

	publicCert, err := readCertificate(ctx, publicPath)
	if err != nil {
		return false, err
	}

	onDisk := base64.StdEncoding.EncodeToString(publicCert.Raw)
	if existing.PublicKey != onDisk {
		return true, nil
	}

	return false, nil
}
