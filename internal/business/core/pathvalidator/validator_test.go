package pathvalidator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
)

func newTestConfiguration() *configuration.Configuration {
	return configuration.NewWithOverrides(map[string]string{
		"nginx-ignition.nginx.config-path":  "/srv/nginx",
		"nginx-ignition.vpn.config-path":    "/srv/vpn",
		"nginx-ignition.database.data-path": "/srv/data",
	})
}

func newTestValidator() *Validator {
	return New(newTestConfiguration())
}

func Test_Validator(t *testing.T) {
	t.Run("Validate", func(t *testing.T) {
		t.Run("accepts unrelated absolute path", func(t *testing.T) {
			cleaned, ok := newTestValidator().Validate("/var/cache/lab")

			assert.True(t, ok)
			assert.Equal(t, "/var/cache/lab", cleaned)
		})

		t.Run("cleans redundant segments", func(t *testing.T) {
			cleaned, ok := newTestValidator().Validate("/var/cache/./lab")

			assert.True(t, ok)
			assert.Equal(t, "/var/cache/lab", cleaned)
		})

		t.Run("rejects empty path", func(t *testing.T) {
			_, ok := newTestValidator().Validate("")

			assert.False(t, ok)
		})

		t.Run("rejects whitespace-only path", func(t *testing.T) {
			_, ok := newTestValidator().Validate("   ")

			assert.False(t, ok)
		})

		t.Run("rejects relative path", func(t *testing.T) {
			_, ok := newTestValidator().Validate("relative/path")

			assert.False(t, ok)
		})

		t.Run("rejects path with null character", func(t *testing.T) {
			_, ok := newTestValidator().Validate("/var/cache/lab\x00")

			assert.False(t, ok)
		})

		t.Run("rejects path with control character", func(t *testing.T) {
			_, ok := newTestValidator().Validate("/var/cache/la\nb")

			assert.False(t, ok)
		})

		t.Run("rejects path with nginx variable", func(t *testing.T) {
			_, ok := newTestValidator().Validate("/var/cache/$arg_dir")

			assert.False(t, ok)
		})

		t.Run("rejects oversized path", func(t *testing.T) {
			path := "/" + strings.Repeat("a", maximumPathLength)
			_, ok := newTestValidator().Validate(path)

			assert.False(t, ok)
		})

		t.Run("accepts path at maximum length", func(t *testing.T) {
			path := "/" + strings.Repeat("a", maximumPathLength-1)
			cleaned, ok := newTestValidator().Validate(path)

			assert.True(t, ok)
			assert.Equal(t, path, cleaned)
		})

		t.Run("rejects path inside symlink to protected path", func(t *testing.T) {
			root := t.TempDir()
			dataPath := filepath.Join(root, "data")
			require.NoError(t, os.MkdirAll(dataPath, 0o755))
			linkPath := filepath.Join(root, "link")
			if err := os.Symlink(dataPath, linkPath); err != nil {
				t.Skipf("unable to create symlink: %v", err)
			}

			validator := New(configuration.NewWithOverrides(map[string]string{
				"nginx-ignition.database.data-path": dataPath,
			}))
			_, ok := validator.Validate(filepath.Join(linkPath, "sub", "nginx-ignition.db"))

			assert.False(t, ok)
		})

		t.Run("rejects path inside nginx config path", func(t *testing.T) {
			_, ok := newTestValidator().Validate("/srv/nginx/cache")

			assert.False(t, ok)
		})

		t.Run("rejects path inside vpn config path", func(t *testing.T) {
			_, ok := newTestValidator().Validate("/srv/vpn/sub")

			assert.False(t, ok)
		})

		t.Run("rejects path equal to database data path", func(t *testing.T) {
			_, ok := newTestValidator().Validate("/srv/data")

			assert.False(t, ok)
		})

		t.Run("rejects ancestor of used paths", func(t *testing.T) {
			_, ok := newTestValidator().Validate("/srv")

			assert.False(t, ok)
		})

		t.Run("rejects traversal into used path", func(t *testing.T) {
			_, ok := newTestValidator().Validate("/srv/nginx/../data")

			assert.False(t, ok)
		})
	})

	t.Run("resolvePaths", func(t *testing.T) {
		t.Run("returns absolute paths from configuration", func(t *testing.T) {
			paths := resolvePaths(newTestConfiguration())

			assert.Equal(t, []string{"/srv/nginx", "/srv/vpn", "/srv/data"}, paths)
		})

		t.Run("resolves relative paths", func(t *testing.T) {
			cfg := configuration.NewWithOverrides(map[string]string{
				"nginx-ignition.nginx.config-path":  "/srv/nginx",
				"nginx-ignition.vpn.config-path":    "relative/vpn",
				"nginx-ignition.database.data-path": "/srv/data",
			})

			paths := resolvePaths(cfg)

			expectedRelative, err := filepath.Abs("relative/vpn")
			require.NoError(t, err)
			assert.Equal(
				t,
				[]string{
					resolveSymlinks("/srv/nginx"),
					resolveSymlinks(expectedRelative),
					resolveSymlinks("/srv/data"),
				},
				paths,
			)
		})

		t.Run("resolves symlinks in configured paths", func(t *testing.T) {
			root := t.TempDir()
			dataPath := filepath.Join(root, "data")
			require.NoError(t, os.MkdirAll(dataPath, 0o755))
			linkPath := filepath.Join(root, "link")
			if err := os.Symlink(dataPath, linkPath); err != nil {
				t.Skipf("unable to create symlink: %v", err)
			}

			cfg := configuration.NewWithOverrides(map[string]string{
				"nginx-ignition.database.data-path": linkPath,
			})

			paths := resolvePaths(cfg)

			assert.Contains(t, paths, resolveSymlinks(dataPath))
		})
	})

	t.Run("overlaps", func(t *testing.T) {
		t.Run("equal paths overlap", func(t *testing.T) {
			assert.True(t, overlaps("/srv/data", "/srv/data"))
		})

		t.Run("descendant overlaps base", func(t *testing.T) {
			assert.True(t, overlaps("/srv/data/sub", "/srv/data"))
		})

		t.Run("ancestor overlaps child", func(t *testing.T) {
			assert.True(t, overlaps("/srv", "/srv/data"))
		})

		t.Run("sibling paths do not overlap", func(t *testing.T) {
			assert.False(t, overlaps("/srv/data", "/srv/vpn"))
		})

		t.Run("unrelated paths do not overlap", func(t *testing.T) {
			assert.False(t, overlaps("/var/cache/lab", "/srv/data"))
		})
	})
}
