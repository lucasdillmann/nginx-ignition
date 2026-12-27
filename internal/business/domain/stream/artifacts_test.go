package stream

import (
	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/configuration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
)

func newTestPathValidator() *pathvalidator.Validator {
	return pathvalidator.New(configuration.NewWithOverrides(map[string]string{
		"nginx-ignition.nginx.config-path":  "/srv/nginx",
		"nginx-ignition.vpn.config-path":    "/srv/vpn",
		"nginx-ignition.database.data-path": "/srv/data",
	}))
}

func newStream() *Stream {
	return &Stream{
		ID:   uuid.New(),
		Name: "test",
		Type: SimpleType,
		Binding: Address{
			Protocol: TCPProtocol,
			Address:  "127.0.0.1",
			Port:     new(8080),
		},
		DefaultBackend: Backend{
			Address: Address{
				Protocol: TCPProtocol,
				Address:  "127.0.0.1",
				Port:     new(8081),
			},
		},
	}
}
