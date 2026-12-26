package validator

import (
	"context"
	"fmt"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/constants"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/dynamicfields"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/validation"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/certificate"
	"github.com/lucasdillmann/nginx-ignition/internal/certificate/core/domainrules"
)

func Validate(
	ctx context.Context,
	pathValidator *pathvalidator.Validator,
	request *certificate.IssueRequest,
	domainRules domainrules.DomainRules,
) error {
	violations := append(validateBaseFields(ctx, request), domainRules.Validate(ctx, request)...)

	dynamicFieldsResult := dynamicfields.Validate(
		ctx,
		pathValidator,
		domainRules.DynamicFields(),
		request.Parameters,
	)
	if dynamicFieldsResult != nil {
		violations = append(violations, dynamicFieldsResult.Violations...)
	}

	if len(violations) > 0 {
		return validation.NewError(violations)
	}

	return nil
}

func validateBaseFields(
	ctx context.Context,
	request *certificate.IssueRequest,
) []validation.ConsistencyViolation {
	violations := make([]validation.ConsistencyViolation, 0)
	if len(request.DomainNames) == 0 {
		violations = append(violations, validation.ConsistencyViolation{
			Path:    "domainNames",
			Message: i18n.M(ctx, i18n.K.CommonAtLeastOneRequired),
		})
	}

	for index, domainName := range request.DomainNames {
		if !constants.TLDPattern.MatchString(domainName) {
			violations = append(violations, validation.ConsistencyViolation{
				Path:    fmt.Sprintf("domainNames[%d]", index),
				Message: i18n.M(ctx, i18n.K.CommonInvalidDomainName),
			})
		}
	}

	return violations
}
