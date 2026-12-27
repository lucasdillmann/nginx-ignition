package pathvalidator

import (
	"path/filepath"
	"slices"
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
	if len(path) > maximumPathLength {
		return "", false
	}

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

	return resolveSymlinksFromAncestor(path)
}

func resolveSymlinksFromAncestor(path string) string {
	current := path
	suffix := make([]string, 0)

	for {
		parent := filepath.Dir(current)
		if parent == current {
			return path
		}

		suffix = append(suffix, filepath.Base(current))
		current = parent

		resolved, err := filepath.EvalSymlinks(current)
		if err != nil {
			continue
		}

		for _, s := range slices.Backward(suffix) {
			resolved = filepath.Join(resolved, s)
		}

		return filepath.Clean(resolved)
	}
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
