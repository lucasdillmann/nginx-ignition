package letsencrypt

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	acmelog "github.com/go-acme/lego/v5/log"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/coreerror"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/dynamicfields"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/certificate"
	"github.com/lucasdillmann/nginx-ignition/internal/certificate/core/validator"
)

const (
	certificateProviderID = "LETS_ENCRYPT"
	privateKeySize        = 2048
)

type Provider struct {
	configuration *configuration.Configuration
	pathValidator *pathvalidator.Validator
}

func New(
	cfg *configuration.Configuration,
	pathValidator *pathvalidator.Validator,
) *Provider {
	acmelog.SetDefault(slog.New(&logAdapter{}))

	return &Provider{
		configuration: cfg,
		pathValidator: pathValidator,
	}
}

func (p *Provider) ID() string {
	return certificateProviderID
}

func (p *Provider) Name(ctx context.Context) *i18n.Message {
	return i18n.M(ctx, i18n.K.CertificateLetsencryptName)
}

func (p *Provider) DynamicFields(ctx context.Context) []dynamicfields.DynamicField {
	return resolveDynamicFields(ctx)
}

func (p *Provider) Priority() int {
	return 1
}

func (p *Provider) Issue(
	ctx context.Context,
	request *certificate.IssueRequest,
) (*certificate.Certificate, error) {
	if err := validator.Validate(
		ctx,
		p.pathValidator,
		request,
		validationRules{p.DynamicFields(ctx)},
	); err != nil {
		return nil, err
	}

	reportInfo(
		ctx,
		"Preparing to issue a certificate for: %s",
		strings.Join(request.DomainNames, ", "),
	)

	productionEnvironment, err := p.isProductionEnvironment()
	if err != nil {
		return nil, err
	}

	email, _ := request.Parameters[emailAddressFieldID].(string)

	usrKey, err := rsa.GenerateKey(rand.Reader, privateKeySize)
	if err != nil {
		return nil, coreerror.New(
			i18n.M(ctx, i18n.K.CertificateLetsencryptGeneratePrivateKey),
			false,
		)
	}

	reportInfo(ctx, "Generated the ACME account private key")

	user := userDetails{
		email:      email,
		privateKey: usrKey,
		newAccount: true,
	}

	return issueCertificate(
		ctx,
		user,
		request.DomainNames,
		request.Parameters,
		productionEnvironment,
	)
}

func (p *Provider) Renew(
	ctx context.Context,
	cert *certificate.Certificate,
) (*certificate.Certificate, error) {
	reportInfo(
		ctx,
		"Preparing to renew the certificate for: %s",
		strings.Join(cert.DomainNames, ", "),
	)

	var metadata *certificateMetadata
	if err := json.Unmarshal([]byte(*cert.Metadata), &metadata); err != nil {
		return nil, coreerror.New(i18n.M(ctx, i18n.K.CertificateLetsencryptParseMetadata), false)
	}

	encodedPrivKey, err := base64.StdEncoding.DecodeString(metadata.UserPrivateKey)
	if err != nil {
		return nil, coreerror.New(i18n.M(ctx, i18n.K.CertificateLetsencryptDecodePrivateKey), false)
	}

	privKey, err := x509.ParsePKCS1PrivateKey(encodedPrivKey)
	if err != nil {
		return nil, coreerror.New(i18n.M(ctx, i18n.K.CertificateLetsencryptParsePrivateKey), false)
	}

	user := userDetails{
		email:      metadata.UserMail,
		privateKey: privKey,
		newAccount: false,
	}

	return issueCertificate(
		ctx,
		user,
		cert.DomainNames,
		cert.Parameters,
		metadata.ProductionEnvironment,
	)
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

func (p *Provider) isProductionEnvironment() (bool, error) {
	return p.configuration.GetBoolean("nginx-ignition.certificate.lets-encrypt.production")
}
