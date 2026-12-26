package host

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/constants"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/validation"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/valuerange"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/accesslist"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/binding"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/cache"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/certificate"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/integration"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/vpn"
)

type validator struct {
	hostRepository      Repository
	integrationCommands integration.Commands
	vpnCommands         vpn.Commands
	accessListCommands  accesslist.Commands
	cacheCommands       cache.Commands
	rateLimitCommands   ratelimit.Commands
	bindingCommands     binding.Commands
	certificateCommands certificate.Commands
	pathValidator       *pathvalidator.Validator
	delegate            *validation.ConsistencyValidator
}

func newValidator(
	hostRepository Repository,
	integrationCommands integration.Commands,
	vpnCommands vpn.Commands,
	accessListCommands accesslist.Commands,
	cacheCommands cache.Commands,
	rateLimitCommands ratelimit.Commands,
	bindingCommands binding.Commands,
	certificateCommands certificate.Commands,
	pathValidator *pathvalidator.Validator,
) *validator {
	return &validator{
		hostRepository:      hostRepository,
		integrationCommands: integrationCommands,
		vpnCommands:         vpnCommands,
		accessListCommands:  accessListCommands,
		cacheCommands:       cacheCommands,
		rateLimitCommands:   rateLimitCommands,
		bindingCommands:     bindingCommands,
		certificateCommands: certificateCommands,
		pathValidator:       pathValidator,
		delegate:            validation.NewValidator(),
	}
}

const (
	bindingsPath = "bindings"
)

var (
	redirectStatusCodeRange = valuerange.New(300, 399)
	statusCodeRange         = valuerange.New(100, 599)
)

func (v *validator) validate(ctx context.Context, host *Host) error {
	if err := v.validateDefaultFlag(ctx, host); err != nil {
		return err
	}

	if err := v.validateBindings(ctx, host); err != nil {
		return err
	}

	v.validateDomainNames(ctx, host)
	if err := v.validateRoutes(ctx, host); err != nil {
		return err
	}

	if err := v.validateVPNs(ctx, host); err != nil {
		return err
	}

	if err := v.validateAccessList(ctx, host.AccessListID, "accessListId"); err != nil {
		return err
	}

	if err := v.validateCache(ctx, host.CacheID, "cacheId"); err != nil {
		return err
	}

	if err := v.validateRateLimits(ctx, host.RateLimitIDs, "rateLimitIds"); err != nil {
		return err
	}

	return v.delegate.Result()
}

func (v *validator) validateDefaultFlag(ctx context.Context, host *Host) error {
	if !host.DefaultServer {
		return nil
	}

	defaultServer, err := v.hostRepository.FindDefault(ctx)
	if err != nil {
		return err
	}

	if defaultServer != nil && host.ID != defaultServer.ID {
		v.delegate.Add("defaultServer", i18n.M(ctx, i18n.K.CoreHostDefaultAlreadyExists))
	}

	if len(host.DomainNames) > 0 {
		v.delegate.Add(
			"domainNames",
			i18n.M(ctx, i18n.K.CoreHostDomainMustBeEmptyForDefault),
		)
	}

	return nil
}

func (v *validator) validateDomainNames(ctx context.Context, host *Host) {
	if len(host.DomainNames) == 0 && !host.DefaultServer {
		v.delegate.Add("domainNames", i18n.M(ctx, i18n.K.CommonAtLeastOneRequired))
	}

	for index, domainName := range host.DomainNames {
		if !constants.TLDPattern.MatchString(domainName) {
			v.delegate.Add(
				fmt.Sprintf("domainNames[%d]", index),
				i18n.M(ctx, i18n.K.CommonInvalidDomainName),
			)
		}
	}
}

func (v *validator) validateBindings(ctx context.Context, host *Host) error {
	if host.UseGlobalBindings && len(host.Bindings) > 0 {
		v.delegate.Add(
			bindingsPath,
			i18n.M(ctx, i18n.K.CoreHostBindingsMustBeEmptyForGlobal),
		)
	}

	if !host.UseGlobalBindings {
		if len(host.Bindings) == 0 {
			v.delegate.Add(bindingsPath, i18n.M(ctx, i18n.K.CommonAtLeastOneRequired))
		}

		for index, b := range host.Bindings {
			if err := v.bindingCommands.Validate(
				ctx,
				bindingsPath,
				index,
				&b,
				v.delegate,
			); err != nil {
				return err
			}
		}
	}

	return nil
}

func (v *validator) validateRoutes(ctx context.Context, host *Host) error {
	if len(host.Routes) == 0 {
		v.delegate.Add("routes", i18n.M(ctx, i18n.K.CommonAtLeastOneRequired))
	}

	priorityMap := make(map[int]int)
	for _, route := range host.Routes {
		priorityMap[route.Priority]++
	}

	for priority, count := range priorityMap {
		if count > 1 {
			v.delegate.Add(
				"routes",
				i18n.M(ctx, i18n.K.CoreHostDuplicatedRoutePriority).V("priority", priority),
			)
		}
	}

	distinctPaths := make(map[string]bool)
	for index, route := range host.Routes {
		if err := v.validateRoute(ctx, &route, index, &distinctPaths); err != nil {
			return err
		}
	}

	return nil
}

func (v *validator) validateRoute(
	ctx context.Context,
	route *Route,
	index int,
	distinctPaths *map[string]bool,
) error {
	if (*distinctPaths)[route.SourcePath] {
		v.delegate.Add(
			buildIndexedRoutePath(index, "sourcePath"),
			i18n.M(ctx, i18n.K.CoreHostDuplicatedSourcePath),
		)
	} else {
		(*distinctPaths)[route.SourcePath] = true
	}

	if err := v.validateAccessList(
		ctx,
		route.AccessListID,
		buildIndexedRoutePath(index, "accessListId"),
	); err != nil {
		return err
	}

	if err := v.validateCache(
		ctx,
		route.CacheID,
		buildIndexedRoutePath(index, "cacheId"),
	); err != nil {
		return err
	}

	if len(route.RateLimitIDs) > 0 && !supportsRouteRateLimits(route.Type) {
		v.delegate.Add(
			buildIndexedRoutePath(index, "rateLimitIds"),
			i18n.M(ctx, i18n.K.CoreHostRouteRateLimitNotSupportedForType),
		)
	}

	if err := v.validateRateLimits(
		ctx,
		route.RateLimitIDs,
		buildIndexedRoutePath(index, "rateLimitIds"),
	); err != nil {
		return err
	}

	v.validateRouteProtocol(ctx, route, index)

	switch route.Type {
	case ProxyRouteType:
		v.validateProxyRoute(ctx, route, index)
	case RedirectRouteType:
		v.validateRedirectRoute(ctx, route, index)
	case StaticResponseRouteType:
		v.validateStaticResponseRoute(ctx, route, index)
	case IntegrationRouteType:
		return v.validateIntegrationRoute(ctx, route, index)
	case ExecuteCodeRouteType:
		v.validateExecuteCodeRoute(ctx, route, index)
	case StaticFilesRouteType:
		v.validateStaticFilesRoute(ctx, route, index)
	default:
		v.delegate.Add(
			buildIndexedRoutePath(index, "type"),
			i18n.M(ctx, i18n.K.CommonInvalidValue),
		)
	}

	return nil
}

func (v *validator) validateRouteProtocol(ctx context.Context, route *Route, index int) {
	switch route.Protocol {
	case "", HTTP10RouteProtocol, HTTP11RouteProtocol, GRPCRouteProtocol:
	default:
		v.delegate.Add(
			buildIndexedRoutePath(index, "protocol"),
			i18n.M(ctx, i18n.K.CommonInvalidValue),
		)
	}
}

func (v *validator) validateStaticFilesRoute(ctx context.Context, route *Route, index int) {
	targetURIField := buildIndexedRoutePath(index, "targetUri")
	if route.TargetURI == nil || strings.TrimSpace(*route.TargetURI) == "" {
		v.delegate.Add(
			targetURIField,
			i18n.M(ctx, i18n.K.CoreHostTargetUriRequired).V("type", "directory"),
		)
		return
	}

	if !strings.HasPrefix(*route.TargetURI, "/") {
		v.delegate.Add(targetURIField, i18n.M(ctx, i18n.K.CommonStartsWithSlashRequired))
		return
	}

	if _, ok := v.pathValidator.Validate(*route.TargetURI); !ok {
		v.delegate.Add(targetURIField, i18n.M(ctx, i18n.K.CoreCommonPathNotAllowed))
	}
}

func (v *validator) validateProxyRoute(ctx context.Context, route *Route, index int) {
	targetURIField := buildIndexedRoutePath(index, "targetUri")
	if route.TargetURI == nil || strings.TrimSpace(*route.TargetURI) == "" {
		v.delegate.Add(
			targetURIField,
			i18n.M(ctx, i18n.K.CoreHostTargetUriRequired).V("type", "proxy"),
		)
	} else {
		if _, err := url.Parse(*route.TargetURI); err != nil {
			v.delegate.Add(targetURIField, i18n.M(ctx, i18n.K.CommonInvalidUrl))
		}
	}
}

func (v *validator) validateRedirectRoute(ctx context.Context, route *Route, index int) {
	targetURIField := buildIndexedRoutePath(index, "targetUri")
	if route.TargetURI == nil || strings.TrimSpace(*route.TargetURI) == "" {
		v.delegate.Add(
			targetURIField,
			i18n.M(ctx, i18n.K.CoreHostTargetUriRequired).V("type", "redirect"),
		)
	} else {
		if _, err := url.ParseRequestURI(*route.TargetURI); err != nil {
			v.delegate.Add(targetURIField, i18n.M(ctx, i18n.K.CoreHostInvalidUri))
		}
	}

	if route.RedirectCode == nil || !redirectStatusCodeRange.Contains(*route.RedirectCode) {
		v.delegate.Add(
			buildIndexedRoutePath(index, "redirectCode"),
			i18n.M(ctx, i18n.K.CommonBetweenValues).
				V("min", redirectStatusCodeRange.Min).
				V("max", redirectStatusCodeRange.Max),
		)
	}
}

func (v *validator) validateStaticResponseRoute(ctx context.Context, route *Route, index int) {
	if route.Response == nil {
		v.delegate.Add(
			buildIndexedRoutePath(index, "response"),
			i18n.M(ctx, i18n.K.CoreHostStaticResponseRequired),
		)
		return
	}

	if !statusCodeRange.Contains(route.Response.StatusCode) {
		v.delegate.Add(
			buildIndexedRoutePath(index, "response.statusCode"),
			i18n.M(ctx, i18n.K.CommonBetweenValues).
				V("min", statusCodeRange.Min).
				V("max", statusCodeRange.Max),
		)
	}
}

func (v *validator) validateIntegrationRoute(ctx context.Context, route *Route, index int) error {
	requiredMessage := i18n.M(ctx, i18n.K.CoreHostIntegrationRequired)

	if route.Integration == nil {
		v.delegate.Add(buildIndexedRoutePath(index, "integration"), requiredMessage)
		return nil
	}

	exists, err := v.integrationCommands.Exists(ctx, route.Integration.IntegrationID)
	if err != nil {
		return err
	}

	if !*exists {
		v.delegate.Add(buildIndexedRoutePath(index, "integration.integrationId"), requiredMessage)
	}

	if strings.TrimSpace(route.Integration.OptionID) == "" {
		v.delegate.Add(buildIndexedRoutePath(index, "integration.optionId"), requiredMessage)
	}

	if route.TargetURI != nil && strings.TrimSpace(*route.TargetURI) != "" {
		if _, err := url.ParseRequestURI(*route.TargetURI); err != nil {
			fieldPath := buildIndexedRoutePath(index, "targetUri")
			v.delegate.Add(fieldPath, i18n.M(ctx, i18n.K.CoreHostInvalidUri))
		}
	}

	return nil
}

func (v *validator) validateExecuteCodeRoute(ctx context.Context, route *Route, index int) {
	requiredMessage := i18n.M(ctx, i18n.K.CoreHostSourceCodeRequired)

	if route.SourceCode == nil {
		v.delegate.Add(buildIndexedRoutePath(index, "sourceCode"), requiredMessage)
		return
	}

	if strings.TrimSpace(route.SourceCode.Contents) == "" {
		v.delegate.Add(buildIndexedRoutePath(index, "sourceCode.code"), requiredMessage)
	}

	if route.SourceCode.Language != JavascriptCodeLanguage &&
		route.SourceCode.Language != LuaCodeLanguage {
		v.delegate.Add(
			buildIndexedRoutePath(index, "sourceCode.language"),
			i18n.M(ctx, i18n.K.CommonInvalidValue),
		)
	}

	if route.SourceCode.Language == JavascriptCodeLanguage &&
		(route.SourceCode.MainFunction == nil || strings.TrimSpace(*route.SourceCode.MainFunction) == "") {
		v.delegate.Add(
			buildIndexedRoutePath(index, "sourceCode.mainFunction"),
			i18n.M(ctx, i18n.K.CoreHostJsMainFunctionRequired),
		)
	}
}

func (v *validator) validateVPNs(ctx context.Context, host *Host) error {
	vpnDrivers, err := v.vpnCommands.GetAvailableDrivers(ctx)
	if err != nil {
		return err
	}

	vpnNameUsage := make(map[uuid.UUID]map[string]int)
	for index, value := range host.VPNs {
		if err := v.validateVPNEntry(ctx, &value, index, vpnDrivers, vpnNameUsage); err != nil {
			return err
		}
	}

	return nil
}

func (v *validator) validateVPNEntry(
	ctx context.Context,
	value *VPN,
	index int,
	vpnDrivers []vpn.AvailableDriver,
	vpnNameUsage map[uuid.UUID]map[string]int,
) error {
	basePath := fmt.Sprintf("vpns[%d]", index)
	vpnIDPath := basePath + ".vpnId"
	namePath := basePath + ".name"

	if strings.TrimSpace(value.Name) == "" {
		v.delegate.Add(namePath, i18n.M(ctx, i18n.K.CommonValueMissing))
	} else if !constants.SubdomainNamePattern.MatchString(value.Name) {
		v.delegate.Add(namePath, i18n.M(ctx, i18n.K.CoreHostInvalidVpnName))
	}

	if value.VPNID == uuid.Nil {
		v.delegate.Add(vpnIDPath, i18n.M(ctx, i18n.K.CommonValueMissing))
		return nil
	}

	if vpnNameUsage[value.VPNID] == nil {
		vpnNameUsage[value.VPNID] = make(map[string]int)
	}

	if vpnNameUsage[value.VPNID][value.Name] > 0 {
		v.delegate.Add(namePath, i18n.M(ctx, i18n.K.CoreHostDuplicatedVpnName))
	}

	vpnNameUsage[value.VPNID][value.Name]++

	vpnData, err := v.vpnCommands.Get(ctx, value.VPNID)
	if err != nil {
		return err
	}

	if vpnData == nil {
		v.delegate.Add(vpnIDPath, i18n.M(ctx, i18n.K.CoreHostVpnNotFound))
		return nil
	}

	if !vpnData.Enabled {
		v.delegate.Add(vpnIDPath, i18n.M(ctx, i18n.K.CoreHostVpnDisabled))
	}

	return v.validateVPNCertificate(ctx, vpnData, value, index, vpnDrivers)
}

func (v *validator) validateVPNCertificate(
	ctx context.Context,
	vpnData *vpn.VPN,
	hostVpn *VPN,
	index int,
	vpnDrivers []vpn.AvailableDriver,
) error {
	fieldPath := fmt.Sprintf("vpns[%d].certificateId", index)
	if hostVpn.CertificateID != nil && !hostVpn.EnableHTTPS {
		v.delegate.Add(
			fieldPath,
			i18n.M(ctx, i18n.K.CoreHostVpnCertificateCannotBeInformedIfDisabled),
		)
		return nil
	}

	if !hostVpn.EnableHTTPS {
		return nil
	}

	driver := v.findVPNDriver(vpnData.Driver, vpnDrivers)
	if driver == nil {
		return nil
	}

	if err := v.validateManagedSSLCertificate(ctx, driver, hostVpn, fieldPath); err != nil {
		return err
	}

	v.validateProviderSSLCertificate(ctx, driver, hostVpn, fieldPath)
	return nil
}

func (v *validator) findVPNDriver(
	driverID string,
	vpnDrivers []vpn.AvailableDriver,
) *vpn.AvailableDriver {
	for _, d := range vpnDrivers {
		if d.ID == driverID {
			return &d
		}
	}

	return nil
}

func (v *validator) validateManagedSSLCertificate(
	ctx context.Context,
	driver *vpn.AvailableDriver,
	hostVpn *VPN,
	fieldPath string,
) error {
	if driver.EndpointSSLSupport != vpn.DriverManagedEndpointSSLSupport {
		return nil
	}

	if hostVpn.CertificateID == nil || *hostVpn.CertificateID == uuid.Nil {
		v.delegate.Add(fieldPath, i18n.M(ctx, i18n.K.CoreHostVpnCertificateRequired))
		return nil
	}

	exists, err := v.certificateCommands.Exists(ctx, *hostVpn.CertificateID)
	if err != nil {
		return err
	}

	if !exists {
		v.delegate.Add(fieldPath, i18n.M(ctx, i18n.K.CoreHostVpnCertificateNotFound))
	}

	return nil
}

func (v *validator) validateProviderSSLCertificate(
	ctx context.Context,
	driver *vpn.AvailableDriver,
	hostVpn *VPN,
	fieldPath string,
) {
	if driver.EndpointSSLSupport != vpn.ProviderManagedEndpointSSLSupport {
		return
	}

	if hostVpn.CertificateID != nil && *hostVpn.CertificateID != uuid.Nil {
		v.delegate.Add(fieldPath, i18n.M(ctx, i18n.K.CoreHostVpnCertificateProhibited))
	}
}

func (v *validator) validateRateLimits(
	ctx context.Context,
	rateLimitIDs []uuid.UUID,
	path string,
) error {
	seen := make(map[uuid.UUID]bool, len(rateLimitIDs))

	for _, rateLimitID := range rateLimitIDs {
		if rateLimitID == uuid.Nil {
			v.delegate.Add(path, i18n.M(ctx, i18n.K.CoreHostRateLimitNotFound))
			continue
		}

		if seen[rateLimitID] {
			v.delegate.Add(path, i18n.M(ctx, i18n.K.CoreHostRateLimitDuplicated))
			continue
		}
		seen[rateLimitID] = true

		enabled, err := v.rateLimitCommands.IsEnabled(ctx, rateLimitID)
		if err != nil {
			return err
		}

		if enabled == nil {
			v.delegate.Add(path, i18n.M(ctx, i18n.K.CoreHostRateLimitNotFound))
			continue
		}

		if !*enabled {
			v.delegate.Add(path, i18n.M(ctx, i18n.K.CoreHostRateLimitDisabled))
		}
	}

	return nil
}

func buildIndexedRoutePath(index int, childPath string) string {
	return fmt.Sprintf("routes[%d].%s", index, childPath)
}

func supportsRouteRateLimits(routeType RouteType) bool {
	switch routeType {
	case ProxyRouteType, IntegrationRouteType, StaticFilesRouteType, ExecuteCodeRouteType:
		return true
	default:
		return false
	}
}

func (v *validator) validateAccessList(
	ctx context.Context,
	accessListID *uuid.UUID,
	path string,
) error {
	if accessListID == nil {
		return nil
	}

	exists, err := v.accessListCommands.Exists(ctx, *accessListID)
	if err != nil {
		return err
	}

	if !exists {
		v.delegate.Add(path, i18n.M(ctx, i18n.K.CoreHostAccessListNotFound))
	}

	return nil
}

func (v *validator) validateCache(ctx context.Context, cacheID *uuid.UUID, path string) error {
	if cacheID == nil {
		return nil
	}

	exists, err := v.cacheCommands.Exists(ctx, *cacheID)
	if err != nil {
		return err
	}

	if !exists {
		v.delegate.Add(path, i18n.M(ctx, i18n.K.CoreHostCacheNotFound))
	}

	return nil
}
