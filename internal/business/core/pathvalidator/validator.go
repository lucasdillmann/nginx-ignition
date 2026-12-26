package pathvalidator

import (
	"path/filepath"
	"strings"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
)

type Validator struct {
	paths []string
}

func New(cfg *configuration.Configuration) *Validator {
	return &Validator{
		paths: resolvePaths(cfg),
	}
}

func (v *Validator) Validate(path string) (string, bool) {
	cleaned := filepath.Clean(strings.TrimSpace(path))
	if cleaned == "" || cleaned == "." || !filepath.IsAbs(cleaned) {
		return "", false
	}

	if hasControlCharacters(cleaned) {
		return "", false
	}

	for _, usedPath := range v.paths {
		if overlaps(cleaned, usedPath) {
			return "", false
		}
	}

	return cleaned, true
}

func resolvePaths(cfg *configuration.Configuration) []string {
	keys := []string{
		"nginx-ignition.nginx.config-path",
		"nginx-ignition.vpn.config-path",
		"nginx-ignition.database.data-path",
	}

	paths := make([]string, 0, len(keys))
	for _, key := range keys {
		value, err := cfg.Get(key)
		if err != nil || strings.TrimSpace(value) == "" {
			continue
		}

		cleaned := filepath.Clean(strings.TrimSpace(value))
		if filepath.IsAbs(cleaned) {
			paths = append(paths, cleaned)
		}
	}

	return paths
}

func hasControlCharacters(path string) bool {
	for _, r := range path {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}

	return false
}

func overlaps(a, b string) bool {
	relative, err := filepath.Rel(b, a)
	if err == nil && !escapesBase(relative) {
		return true
	}

	relative, err = filepath.Rel(a, b)
	return err == nil && !escapesBase(relative)
}

func escapesBase(relative string) bool {
	return relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator))
}
