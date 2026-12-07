package host

import (
	"encoding/json"
	"sort"

	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/binding"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/host"
)

func toDomain(model *hostModel) (*host.Host, error) {
	bindings := make([]binding.Binding, len(model.Bindings))
	for index, b := range model.Bindings {
		bindings[index] = binding.Binding{
			ID:            b.ID,
			Type:          binding.Type(b.Type),
			IP:            b.IP,
			Port:          b.Port,
			CertificateID: b.CertificateID,
		}
	}

	vpns := make([]host.VPN, len(model.VPNs))
	for index, vpn := range model.VPNs {
		vpns[index] = host.VPN{
			VPNID:         vpn.VPNID,
			Name:          vpn.Name,
			Host:          vpn.Host,
			CertificateID: vpn.CertificateID,
			EnableHTTPS:   vpn.EnableHTTPS,
		}
	}

	routes := make([]host.Route, len(model.Routes))
	for index, route := range model.Routes {
		headers, err := parseHeaders(route.StaticResponseHeaders)
		if err != nil {
			return nil, err
		}

		var response *host.RouteStaticResponse
		if route.StaticResponseCode != nil {
			response = &host.RouteStaticResponse{
				StatusCode: *route.StaticResponseCode,
				Headers:    headers,
				Payload:    route.StaticResponsePayload,
			}
		}

		var integration *host.RouteIntegrationConfig
		if route.IntegrationOptionID != nil {
			integration = &host.RouteIntegrationConfig{
				IntegrationID: *route.IntegrationID,
				OptionID:      *route.IntegrationOptionID,
				UseHTTPS:      route.IntegrationUseHTTPS,
			}
		}

		var sourceCode *host.RouteSourceCode
		if route.CodeLanguage != nil {
			sourceCode = &host.RouteSourceCode{
				Language:     host.CodeLanguage(*route.CodeLanguage),
				Contents:     *route.CodeContents,
				MainFunction: route.CodeMainFunction,
			}
		}

		routes[index] = host.Route{
			ID:           route.ID,
			Priority:     route.Priority,
			Enabled:      route.Enabled,
			Type:         host.RouteType(route.Type),
			SourcePath:   route.SourcePath,
			TargetURI:    route.TargetURI,
			RedirectCode: route.RedirectCode,
			AccessListID: route.AccessListID,
			CacheID:      route.CacheID,
			RateLimitIDs: hostRouteRateLimitIDs(route.RateLimits),
			Protocol:     toRouteProtocol(route.Protocol),
			Settings: host.RouteSettings{
				IncludeForwardHeaders:   route.IncludeForwardHeaders,
				ProxySSLServerName:      route.ProxySSLServerName,
				IgnoreSSLErrors:         route.IgnoreSSLErrors,
				KeepOriginalDomainName:  route.KeepOriginalDomainName,
				DirectoryListingEnabled: route.DirectoryListingEnabled,
				IndexFile:               route.IndexFile,
				Custom:                  route.CustomSettings,
			},
			Response:    response,
			Integration: integration,
			SourceCode:  sourceCode,
		}
	}

	return &host.Host{
		ID:                model.ID,
		Enabled:           model.Enabled,
		DefaultServer:     model.DefaultServer,
		UseGlobalBindings: model.UseGlobalBindings,
		DomainNames:       model.DomainNames,
		Routes:            routes,
		Bindings:          bindings,
		VPNs:              vpns,
		FeatureSet: host.FeatureSet{
			WebsocketSupport:    model.WebsocketSupport,
			HTTP2Support:        model.HTTP2Support,
			RedirectHTTPToHTTPS: model.RedirectHTTPToHTTPS,
			StatsEnabled:        model.StatsEnabled,
		},
		AccessListID: model.AccessListID,
		CacheID:      model.CacheID,
		RateLimitIDs: hostRateLimitIDs(model.RateLimits),
	}, nil
}

func toModel(domain *host.Host) (*hostModel, error) {
	bindings := make([]hostBindingModel, len(domain.Bindings))
	for index, b := range domain.Bindings {
		bindings[index] = hostBindingModel{
			ID:            b.ID,
			HostID:        domain.ID,
			Type:          string(b.Type),
			IP:            b.IP,
			Port:          b.Port,
			CertificateID: b.CertificateID,
		}
	}

	vpns := make([]hostVpnModel, len(domain.VPNs))
	for index, vpn := range domain.VPNs {
		vpns[index] = hostVpnModel{
			HostID:        domain.ID,
			VPNID:         vpn.VPNID,
			Name:          vpn.Name,
			Host:          vpn.Host,
			CertificateID: vpn.CertificateID,
			EnableHTTPS:   vpn.EnableHTTPS,
		}
	}

	routes := make([]hostRouteModel, len(domain.Routes))
	for index, route := range domain.Routes {
		var responseHeaders, responsePayload *string
		var responseStatusCode *int

		if route.Response != nil {
			var err error
			responseHeaders, err = formatHeaders(route.Response.Headers)
			if err != nil {
				return nil, err
			}

			responsePayload = route.Response.Payload
			responseStatusCode = &route.Response.StatusCode
		}

		var integrationID *uuid.UUID
		var integrationOptionID *string
		var integrationUseHTTPS bool
		if route.Integration != nil {
			integrationID = &route.Integration.IntegrationID
			integrationOptionID = &route.Integration.OptionID
			integrationUseHTTPS = route.Integration.UseHTTPS
		}

		var codeLanguage, codeContents, codeMainFunction *string
		if route.SourceCode != nil {
			codeLanguage = (*string)(&route.SourceCode.Language)
			codeContents = &route.SourceCode.Contents
			codeMainFunction = route.SourceCode.MainFunction
		}

		routes[index] = hostRouteModel{
			ID:                      route.ID,
			HostID:                  domain.ID,
			Priority:                route.Priority,
			Type:                    string(route.Type),
			SourcePath:              route.SourcePath,
			TargetURI:               route.TargetURI,
			CustomSettings:          route.Settings.Custom,
			Protocol:                toRouteProtocolValue(route.Protocol),
			StaticResponseCode:      responseStatusCode,
			StaticResponsePayload:   responsePayload,
			StaticResponseHeaders:   responseHeaders,
			RedirectCode:            route.RedirectCode,
			IntegrationID:           integrationID,
			IntegrationOptionID:     integrationOptionID,
			IncludeForwardHeaders:   route.Settings.IncludeForwardHeaders,
			ProxySSLServerName:      route.Settings.ProxySSLServerName,
			IgnoreSSLErrors:         route.Settings.IgnoreSSLErrors,
			KeepOriginalDomainName:  route.Settings.KeepOriginalDomainName,
			DirectoryListingEnabled: route.Settings.DirectoryListingEnabled,
			IndexFile:               route.Settings.IndexFile,
			IntegrationUseHTTPS:     integrationUseHTTPS,
			AccessListID:            route.AccessListID,
			CacheID:                 route.CacheID,
			CodeLanguage:            codeLanguage,
			CodeContents:            codeContents,
			CodeMainFunction:        codeMainFunction,
			Enabled:                 route.Enabled,
			RateLimits:              toRouteRateLimitModels(route.RateLimitIDs),
		}
	}

	return &hostModel{
		ID:                  domain.ID,
		Enabled:             domain.Enabled,
		DefaultServer:       domain.DefaultServer,
		DomainNames:         domain.DomainNames,
		WebsocketSupport:    domain.FeatureSet.WebsocketSupport,
		HTTP2Support:        domain.FeatureSet.HTTP2Support,
		RedirectHTTPToHTTPS: domain.FeatureSet.RedirectHTTPToHTTPS,
		StatsEnabled:        domain.FeatureSet.StatsEnabled,
		UseGlobalBindings:   domain.UseGlobalBindings,
		AccessListID:        domain.AccessListID,
		CacheID:             domain.CacheID,
		RateLimits:          toHostRateLimitModels(domain.RateLimitIDs),
		Bindings:            bindings,
		Routes:              routes,
		VPNs:                vpns,
	}, nil
}

func parseHeaders(headers *string) (map[string]string, error) {
	if headers == nil {
		return nil, nil
	}
	var result map[string]string
	if err := json.Unmarshal([]byte(*headers), &result); err != nil {
		return nil, err
	}
	return result, nil
}

func formatHeaders(headers map[string]string) (*string, error) {
	if headers == nil {
		return nil, nil
	}
	result, err := json.Marshal(headers)
	if err != nil {
		return nil, err
	}
	return new(string(result)), nil
}

func toRouteProtocol(value string) host.RouteProtocol {
	if value == "" {
		return host.HTTP11RouteProtocol
	}

	return host.RouteProtocol(value)
}

func toHostRateLimitModels(ids []uuid.UUID) []hostRateLimitModel {
	items := make([]hostRateLimitModel, len(ids))
	for index, id := range ids {
		items[index] = hostRateLimitModel{RateLimitID: id, SortOrder: index}
	}

	return items
}

func toRouteRateLimitModels(ids []uuid.UUID) []hostRouteRateLimitModel {
	items := make([]hostRouteRateLimitModel, len(ids))
	for index, id := range ids {
		items[index] = hostRouteRateLimitModel{RateLimitID: id, SortOrder: index}
	}

	return items
}

func hostRateLimitIDs(items []hostRateLimitModel) []uuid.UUID {
	sorted := append([]hostRateLimitModel(nil), items...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].SortOrder < sorted[j].SortOrder
	})

	ids := make([]uuid.UUID, len(sorted))
	for index, item := range sorted {
		ids[index] = item.RateLimitID
	}

	return ids
}

func hostRouteRateLimitIDs(items []hostRouteRateLimitModel) []uuid.UUID {
	sorted := append([]hostRouteRateLimitModel(nil), items...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].SortOrder < sorted[j].SortOrder
	})

	ids := make([]uuid.UUID, len(sorted))
	for index, item := range sorted {
		ids[index] = item.RateLimitID
	}

	return ids
}

func toRouteProtocolValue(value host.RouteProtocol) string {
	if value == "" {
		return string(host.HTTP11RouteProtocol)
	}

	return string(value)
}
