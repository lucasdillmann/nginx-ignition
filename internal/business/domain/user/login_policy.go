package user

import (
	"errors"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
)

type loginPolicy struct {
	enabled                bool
	maxConsecutiveFailures int
	lockSeconds            int
}

func newLoginPolicy(cfg *configuration.Configuration) (*loginPolicy, error) {
	prefixed := cfg.WithPrefix("nginx-ignition.security.login-policy")

	enabled, err := prefixed.GetBoolean("enabled")
	if err != nil {
		return nil, err
	}

	maxConsecutiveFailures, err := prefixed.GetInt("max-consecutive-failures")
	if err != nil {
		return nil, err
	}

	lockSeconds, err := prefixed.GetInt("lock-seconds")
	if err != nil {
		return nil, err
	}

	if maxConsecutiveFailures <= 0 || lockSeconds <= 0 {
		return nil, errors.New("login policy values must be positive")
	}

	return &loginPolicy{
		enabled:                enabled,
		maxConsecutiveFailures: maxConsecutiveFailures,
		lockSeconds:            lockSeconds,
	}, nil
}
