package fields

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/dynamicfields"
)

func Test_DynamicFields(t *testing.T) {
	t.Run("socket path is a socket address field", func(t *testing.T) {
		var fieldType dynamicfields.Type
		for _, field := range DynamicFields(t.Context()) {
			if field.ID == SocketPathFieldID {
				fieldType = field.Type
				break
			}
		}

		assert.Equal(t, dynamicfields.SocketAddressType, fieldType)
	})
}
