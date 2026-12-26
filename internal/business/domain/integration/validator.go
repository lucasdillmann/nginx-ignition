package integration

import (
	"context"
	"strings"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/dynamicfields"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/validation"
)

type validator struct {
	repository    Repository
	driver        Driver
	pathValidator *pathvalidator.Validator
	delegate      *validation.ConsistencyValidator
}

func newValidator(
	repository Repository,
	driver Driver,
	pathValidator *pathvalidator.Validator,
) *validator {
	return &validator{
		repository:    repository,
		driver:        driver,
		pathValidator: pathValidator,
		delegate:      validation.NewValidator(),
	}
}

func (v *validator) validate(ctx context.Context, data *Integration) error {
	inUse, err := v.repository.InUseByID(ctx, data.ID)
	if err != nil {
		return err
	}

	if *inUse && !data.Enabled {
		v.delegate.Add("enabled", i18n.M(ctx, i18n.K.CoreIntegrationCannotDisableInUse))
	}

	if strings.TrimSpace(data.Name) == "" {
		v.delegate.Add("name", i18n.M(ctx, i18n.K.CommonValueMissing))
	}

	if strings.TrimSpace(data.Driver) == "" {
		v.delegate.Add("driver", i18n.M(ctx, i18n.K.CommonValueMissing))
	} else if v.driver == nil {
		v.delegate.Add("driver", i18n.M(ctx, i18n.K.CommonInvalidValue))
	}

	params := data.Parameters
	if params == nil {
		params = map[string]any{}
	}

	if v.driver != nil {
		if err := dynamicfields.Validate(
			ctx,
			v.pathValidator,
			v.driver.ConfigurationFields(ctx),
			params,
		); err != nil {
			for _, violation := range err.Violations {
				v.delegate.Add(violation.Path, violation.Message)
			}
		}
	}

	return v.delegate.Result()
}
