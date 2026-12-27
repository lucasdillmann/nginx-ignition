package dynamicfields

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/validation"
)

func newTestPathValidator() *pathvalidator.Validator {
	return pathvalidator.New(configuration.NewWithOverrides(map[string]string{
		"nginx-ignition.nginx.config-path":  "/srv/nginx",
		"nginx-ignition.vpn.config-path":    "/srv/vpn",
		"nginx-ignition.database.data-path": "/srv/data",
	}))
}

func Test_Validate(t *testing.T) {
	t.Run("reports missing required field", func(t *testing.T) {
		dynamicField := newDynamicField(t.Context())
		dynamicField.ID = "field1"
		dynamicField.Type = SingleLineTextType
		dynamicField.Required = true

		dynamicFields := []DynamicField{*dynamicField}
		err := Validate(t.Context(), newTestPathValidator(), dynamicFields, map[string]any{})

		var consistencyErr *validation.ConsistencyError
		assert.ErrorAs(t, err, &consistencyErr)
		assert.Equal(t, "parameters.field1", consistencyErr.Violations[0].Path)
	})

	t.Run("reports invalid email", func(t *testing.T) {
		dynamicField := newDynamicField(t.Context())
		dynamicField.ID = "email"
		dynamicField.Type = EmailType
		dynamicField.Required = true

		dynamicFields := []DynamicField{*dynamicField}
		assert.Error(t, Validate(
			t.Context(),
			newTestPathValidator(),
			dynamicFields,
			map[string]any{"email": "invalid"},
		))
	})

	t.Run("reports invalid boolean", func(t *testing.T) {
		dynamicField := newDynamicField(t.Context())
		dynamicField.ID = "bool"
		dynamicField.Type = BooleanType
		dynamicField.Required = true

		dynamicFields := []DynamicField{*dynamicField}
		assert.Error(t, Validate(
			t.Context(),
			newTestPathValidator(),
			dynamicFields,
			map[string]any{"bool": "not bool"},
		))
	})

	t.Run("reports invalid enum", func(t *testing.T) {
		dynamicField := newDynamicField(t.Context())
		dynamicField.ID = "enum"
		dynamicField.Type = EnumType
		dynamicField.Required = true
		dynamicField.EnumOptions = []EnumOption{
			{ID: "opt1"},
		}

		dynamicFields := []DynamicField{*dynamicField}
		assert.Error(t, Validate(
			t.Context(),
			newTestPathValidator(),
			dynamicFields,
			map[string]any{"enum": "invalid"},
		))
	})

	t.Run("path type", func(t *testing.T) {
		t.Run("accepts valid absolute path", func(t *testing.T) {
			dynamicField := newDynamicField(t.Context())
			dynamicField.ID = "path"
			dynamicField.Type = PathType
			dynamicField.Required = true

			dynamicFields := []DynamicField{*dynamicField}
			assert.Nil(t, Validate(
				t.Context(),
				newTestPathValidator(),
				dynamicFields,
				map[string]any{"path": "/var/cache/lab"},
			))
		})

		t.Run("rejects protected path", func(t *testing.T) {
			dynamicField := newDynamicField(t.Context())
			dynamicField.ID = "path"
			dynamicField.Type = PathType
			dynamicField.Required = true

			dynamicFields := []DynamicField{*dynamicField}
			err := Validate(
				t.Context(),
				newTestPathValidator(),
				dynamicFields,
				map[string]any{"path": "/srv/nginx/cache"},
			)

			var consistencyErr *validation.ConsistencyError
			assert.ErrorAs(t, err, &consistencyErr)
			assert.Equal(
				t,
				"core/common/path-not-allowed",
				consistencyErr.Violations[0].Message.Key,
			)
		})

		t.Run("rejects relative path", func(t *testing.T) {
			dynamicField := newDynamicField(t.Context())
			dynamicField.ID = "path"
			dynamicField.Type = PathType

			dynamicFields := []DynamicField{*dynamicField}
			assert.Error(t, Validate(
				t.Context(),
				newTestPathValidator(),
				dynamicFields,
				map[string]any{"path": "relative/path"},
			))
		})

		t.Run("rejects non-string value", func(t *testing.T) {
			dynamicField := newDynamicField(t.Context())
			dynamicField.ID = "path"
			dynamicField.Type = PathType

			dynamicFields := []DynamicField{*dynamicField}
			assert.Error(t, Validate(
				t.Context(),
				newTestPathValidator(),
				dynamicFields,
				map[string]any{"path": 123},
			))
		})

		t.Run("rejects empty required path", func(t *testing.T) {
			dynamicField := newDynamicField(t.Context())
			dynamicField.ID = "path"
			dynamicField.Type = PathType
			dynamicField.Required = true

			dynamicFields := []DynamicField{*dynamicField}
			err := Validate(
				t.Context(),
				newTestPathValidator(),
				dynamicFields,
				map[string]any{"path": ""},
			)

			var consistencyErr *validation.ConsistencyError
			assert.ErrorAs(t, err, &consistencyErr)
			assert.Equal(
				t,
				"common/cannot-be-empty",
				consistencyErr.Violations[0].Message.Key,
			)
		})
	})

	t.Run("socket address type", func(t *testing.T) {
		t.Run("accepts valid socket path", func(t *testing.T) {
			dynamicField := newDynamicField(t.Context())
			dynamicField.ID = "socket"
			dynamicField.Type = SocketAddressType
			dynamicField.Required = true

			dynamicFields := []DynamicField{*dynamicField}
			assert.Nil(t, Validate(
				t.Context(),
				newTestPathValidator(),
				dynamicFields,
				map[string]any{"socket": "/var/run/docker.sock"},
			))
		})

		t.Run("rejects protected socket path", func(t *testing.T) {
			dynamicField := newDynamicField(t.Context())
			dynamicField.ID = "socket"
			dynamicField.Type = SocketAddressType

			dynamicFields := []DynamicField{*dynamicField}
			err := Validate(
				t.Context(),
				newTestPathValidator(),
				dynamicFields,
				map[string]any{"socket": "/srv/data/test.sock"},
			)

			var consistencyErr *validation.ConsistencyError
			assert.ErrorAs(t, err, &consistencyErr)
			assert.Equal(
				t,
				"core/common/path-not-allowed",
				consistencyErr.Violations[0].Message.Key,
			)
		})

		t.Run("accepts URL socket address", func(t *testing.T) {
			dynamicField := newDynamicField(t.Context())
			dynamicField.ID = "socket"
			dynamicField.Type = SocketAddressType

			dynamicFields := []DynamicField{*dynamicField}
			assert.Nil(t, Validate(
				t.Context(),
				newTestPathValidator(),
				dynamicFields,
				map[string]any{"socket": "tcp://127.0.0.1:2375"},
			))
		})

		t.Run("accepts Windows named pipe", func(t *testing.T) {
			dynamicField := newDynamicField(t.Context())
			dynamicField.ID = "socket"
			dynamicField.Type = SocketAddressType

			dynamicFields := []DynamicField{*dynamicField}
			assert.Nil(t, Validate(
				t.Context(),
				newTestPathValidator(),
				dynamicFields,
				map[string]any{"socket": "//./pipe/docker_engine"},
			))
		})

		t.Run("rejects non-string value", func(t *testing.T) {
			dynamicField := newDynamicField(t.Context())
			dynamicField.ID = "socket"
			dynamicField.Type = SocketAddressType

			dynamicFields := []DynamicField{*dynamicField}
			assert.Error(t, Validate(
				t.Context(),
				newTestPathValidator(),
				dynamicFields,
				map[string]any{"socket": true},
			))
		})

		t.Run("rejects empty required socket address", func(t *testing.T) {
			dynamicField := newDynamicField(t.Context())
			dynamicField.ID = "socket"
			dynamicField.Type = SocketAddressType
			dynamicField.Required = true

			dynamicFields := []DynamicField{*dynamicField}
			err := Validate(
				t.Context(),
				newTestPathValidator(),
				dynamicFields,
				map[string]any{"socket": ""},
			)

			var consistencyErr *validation.ConsistencyError
			assert.ErrorAs(t, err, &consistencyErr)
			assert.Equal(
				t,
				"common/cannot-be-empty",
				consistencyErr.Violations[0].Message.Key,
			)
		})
	})
}
