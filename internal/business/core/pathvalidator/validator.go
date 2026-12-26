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

	if hasControlCharacters(cleaned) || strings.ContainsRune(cleaned, '$') {
		return "", false
	}

	resolved := resolveSymlinks(cleaned)
	for _, usedPath := range v.paths {
		if overlaps(cleaned, usedPath) || overlaps(resolved, usedPath) {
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

		absolute, err := filepath.Abs(strings.TrimSpace(value))
		if err != nil {
			continue
		}

		paths = append(paths, resolveSymlinks(absolute))
	}

	return paths
}

func resolveSymlinks(path string) string {
	resolved, err := filepath.EvalSymlinks(path)
	if err == nil {
		return filepath.Clean(resolved)
	}

	parent := filepath.Dir(path)
	if parent == path {
		return path
	}

	return filepath.Join(resolveSymlinks(parent), filepath.Base(path))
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
