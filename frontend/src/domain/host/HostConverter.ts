import HostResponse from "./model/HostResponse"
import HostFormValues, {
    HostFormBinding,
    HostFormRoute,
    HostFormRouteIntegration,
    HostFormStaticResponse,
    HostFormVpn,
} from "./model/HostFormValues"
import HostRequest, {
    HostBinding,
    HostRoute,
    HostRouteIntegration,
    HostRouteProtocol,
    HostRouteStaticResponse,
    HostRouteType,
    HostVpn,
} from "./model/HostRequest"
import CertificateService from "../certificate/CertificateService"
import IntegrationService from "../integration/IntegrationService"
import AccessListService from "../accesslist/AccessListService"
import VpnService from "../vpn/VpnService"
import CacheService from "../cache/CacheService"
import RateLimitService from "../ratelimit/RateLimitService"
import RateLimitResponse from "../ratelimit/model/RateLimitResponse"
import AccessListResponse from "../accesslist/model/AccessListResponse"
import CacheResponse from "../cache/model/CacheResponse"
import IntegrationResponse from "../integration/model/IntegrationResponse"
import IntegrationOptionResponse from "../integration/model/IntegrationOptionResponse"
import { CertificateResponse } from "../certificate/model/CertificateResponse"
import VpnResponse from "../vpn/model/VpnResponse"

class HostConverter {
    private readonly certificateService: CertificateService
    private readonly integrationService: IntegrationService
    private readonly accessListService: AccessListService
    private readonly cacheService: CacheService
    private readonly rateLimitService: RateLimitService
    private readonly vpnService: VpnService

    constructor() {
        this.certificateService = new CertificateService()
        this.integrationService = new IntegrationService()
        this.accessListService = new AccessListService()
        this.cacheService = new CacheService()
        this.rateLimitService = new RateLimitService()
        this.vpnService = new VpnService()
    }

    private notNull(value?: any) {
        return value !== undefined && value !== null
    }

    private async resolveReference<T>(
        id: string | undefined,
        fetch: (id: string) => Promise<T | undefined>,
        fallback: (id: string) => T,
    ): Promise<T | undefined> {
        if (!this.notNull(id)) return undefined
        try {
            return await fetch(id!!)
        } catch {
            return fallback(id!!)
        }
    }

    private referenceFallback<T>(id: string, extra?: object): T {
        return { id, name: id, ...extra } as unknown as T
    }

    private staticResponseToFormValues(response: HostRouteStaticResponse): HostFormStaticResponse {
        const { statusCode, payload } = response
        const { headers } = response
        const joinedHeaders = this.notNull(headers)
            ? Object.entries(headers!)
                  .map(([key, value]) => `${key}: ${value}`)
                  .join("\n")
            : ""

        return {
            headers: joinedHeaders,
            statusCode,
            payload,
        }
    }

    private async integrationToFormValues(data: HostRouteIntegration): Promise<HostFormRouteIntegration | undefined> {
        const { integrationId, optionId, useHttps } = data
        const integration = await this.integrationService.getById(integrationId)
        const option = await this.integrationService.getOptionById(integrationId, optionId)
        if (!this.notNull(integration) || !this.notNull(option)) {
            return undefined
        }

        return {
            useHttps,
            integration: integration!!,
            option: option!!,
        }
    }

    private integrationFallback(data: HostRouteIntegration): HostFormRouteIntegration {
        return {
            useHttps: data.useHttps,
            integration: this.referenceFallback<IntegrationResponse>(data.integrationId),
            option: this.referenceFallback<IntegrationOptionResponse>(data.optionId),
        }
    }

    private async routeToFormValues(route: HostRoute): Promise<HostFormRoute> {
        const accessListPromise = this.resolveReference(
            route.accessListId,
            id => this.accessListService.getById(id),
            id => this.referenceFallback<AccessListResponse>(id),
        )
        const cachePromise = this.resolveReference(
            route.cacheId,
            id => this.cacheService.getById(id),
            id => this.referenceFallback<CacheResponse>(id),
        )
        const rateLimitPromise = this.rateLimitsToFormValues(route.rateLimitIds)
        const integrationPromise =
            this.notNull(route.integration) && route.type === HostRouteType.INTEGRATION
                ? this.integrationToFormValues(route.integration!!).catch(() =>
                      this.integrationFallback(route.integration!!),
                  )
                : Promise.resolve(undefined)

        const response = this.notNull(route.response) ? this.staticResponseToFormValues(route.response!!) : undefined

        const [accessList, cache, integration, rateLimit] = await Promise.all([
            accessListPromise,
            cachePromise,
            integrationPromise,
            rateLimitPromise,
        ])
        return {
            ...route,
            response,
            integration,
            accessList,
            cache,
            rateLimit,
        }
    }

    private async rateLimitsToFormValues(rateLimitIds?: string[]): Promise<RateLimitResponse[]> {
        if (!rateLimitIds || rateLimitIds.length === 0) return []

        const rateLimits = await Promise.all(
            rateLimitIds.map(id =>
                this.resolveReference(
                    id,
                    rateLimitId => this.rateLimitService.getById(rateLimitId),
                    rateLimitId => this.referenceFallback<RateLimitResponse>(rateLimitId),
                ),
            ),
        )
        return rateLimits.filter((entry): entry is RateLimitResponse => this.notNull(entry))
    }

    private async bindingToFormValues(binding: HostBinding): Promise<HostFormBinding> {
        const certificate = await this.resolveReference(
            binding.certificateId,
            id => this.certificateService.getById(id),
            id => this.referenceFallback<CertificateResponse>(id, { commonNames: [id], domainNames: [id] }),
        )

        return {
            ...binding,
            certificate,
        }
    }

    private async vpnToFormValues(data: HostVpn): Promise<HostFormVpn | undefined> {
        if (!this.notNull(data.vpnId)) {
            return undefined
        }

        const vpn = await this.resolveReference(
            data.vpnId,
            id => this.vpnService.getById(id),
            id => this.referenceFallback<VpnResponse>(id),
        )
        if (!this.notNull(vpn)) {
            return undefined
        }

        const certificate = await this.resolveReference(
            data.certificateId,
            id => this.certificateService.getById(id),
            id => this.referenceFallback<CertificateResponse>(id, { commonNames: [id], domainNames: [id] }),
        )

        return {
            ...data,
            vpn: vpn!!,
            certificate,
        }
    }

    private formValuesToHeaders(headers: string): Record<string, string> {
        const lines = headers.split("\n").filter(line => line.trim().length > 0)
        const pairs = lines
            .map(line => line.split(":"))
            .filter(line => line.length >= 2)
            .map(([key, ...remaining]) => [key, remaining.join(":")])

        const output: Record<string, string> = {}
        for (const [key, value] of pairs) {
            output[key.trim()] = value.trim()
        }
        return output
    }

    private formValuesToStaticResponse(response: HostFormStaticResponse): HostRouteStaticResponse {
        const { statusCode, payload } = response
        const headers = this.notNull(response.headers) ? this.formValuesToHeaders(response.headers!!) : {}

        return {
            statusCode,
            payload,
            headers,
        }
    }

    private formValuesToIntegration(integration: HostFormRouteIntegration): HostRouteIntegration {
        return {
            useHttps: integration.useHttps,
            integrationId: integration.integration.id,
            optionId: integration.option.id,
        }
    }

    private formValuesToRoute(route: HostFormRoute): HostRoute {
        const {
            priority,
            enabled,
            type,
            settings,
            targetUri,
            sourcePath,
            accessList,
            redirectCode,
            sourceCode,
            cache,
            protocol,
        } = route
        const response =
            type === HostRouteType.STATIC_RESPONSE && this.notNull(route.response)
                ? this.formValuesToStaticResponse(route.response!!)
                : undefined
        const formIntegration = route.integration
        const integration =
            type === HostRouteType.INTEGRATION &&
            this.notNull(formIntegration) &&
            this.notNull(formIntegration!.integration) &&
            this.notNull(formIntegration!.option)
                ? this.formValuesToIntegration(formIntegration!)
                : undefined
        const targetUriForType =
            type === HostRouteType.INTEGRATION ||
            type === HostRouteType.PROXY ||
            type === HostRouteType.REDIRECT ||
            type === HostRouteType.STATIC_FILES
                ? targetUri
                : undefined
        const sourceCodeForType = type === HostRouteType.EXECUTE_CODE ? sourceCode : undefined
        const redirectCodeForType = type === HostRouteType.REDIRECT ? redirectCode : undefined
        const accessListIdForType =
            type === HostRouteType.INTEGRATION || type === HostRouteType.PROXY || type === HostRouteType.STATIC_FILES
                ? accessList?.id
                : undefined

        return {
            priority,
            enabled,
            type,
            protocol: protocol ?? HostRouteProtocol.HTTP_1_1,
            settings,
            targetUri: targetUriForType,
            sourcePath,
            response,
            integration,
            redirectCode: redirectCodeForType,
            sourceCode: sourceCodeForType,
            accessListId: accessListIdForType,
            cacheId: cache?.id,
            rateLimitIds: route.rateLimit?.map(rateLimit => rateLimit.id) ?? [],
        }
    }

    private formValuesToBinding(binding: HostFormBinding): HostBinding {
        const output = {
            ...binding,
            certificateId: binding.certificate?.id,
        }

        delete output.certificate
        return output
    }

    private formValuesToVpn(vpn: HostFormVpn): HostVpn {
        const data = {
            vpnId: vpn.vpn?.id,
            name: vpn.name,
            host: vpn.host,
            enableHttps: vpn.enableHttps ?? false,
            certificateId: vpn.certificate?.id,
        }

        if (!vpn.host || vpn.host.trim() === "") {
            data.host = undefined
        }

        return data
    }

    async responseToFormValues(response: HostResponse): Promise<HostFormValues> {
        const {
            enabled,
            domainNames,
            featureSet,
            defaultServer,
            useGlobalBindings,
            accessListId,
            cacheId,
            rateLimitIds,
        } = response

        const routes = response.routes.map(route => this.routeToFormValues(route))
        const responseBindings = response.bindings ?? []
        const bindingsPromise = Promise.all(responseBindings.map(binding => this.bindingToFormValues(binding)))
        const vpnsPromise = Promise.all(response.vpns.map(vpn => this.vpnToFormValues(vpn)))
        const accessListPromise = this.resolveReference(
            accessListId,
            id => this.accessListService.getById(id),
            id => this.referenceFallback<AccessListResponse>(id),
        )
        const cachePromise = this.resolveReference(
            cacheId,
            id => this.cacheService.getById(id),
            id => this.referenceFallback<CacheResponse>(id),
        )
        const rateLimitPromise = this.rateLimitsToFormValues(rateLimitIds)

        const [bindings, vpnsResolved, accessList, cache, rateLimit] = await Promise.all([
            bindingsPromise,
            vpnsPromise,
            accessListPromise,
            cachePromise,
            rateLimitPromise,
        ])
        const vpns = vpnsResolved.filter((entry): entry is HostFormVpn => this.notNull(entry))

        return {
            enabled,
            bindings,
            vpns,
            featureSet,
            defaultServer,
            useGlobalBindings,
            accessList,
            cache,
            rateLimit,
            domainNames: domainNames ?? [""],
            routes: await Promise.all(routes),
        }
    }

    formValuesToRequest(formValues: HostFormValues): HostRequest {
        const { enabled, domainNames, featureSet, defaultServer, useGlobalBindings, accessList, cache, rateLimit } =
            formValues

        const routes = formValues.routes.map(route => this.formValuesToRoute(route))
        const bindings = useGlobalBindings ? [] : formValues.bindings.map(binding => this.formValuesToBinding(binding))
        const vpns = formValues.vpns?.map(vpn => this.formValuesToVpn(vpn)) ?? []

        return {
            enabled,
            featureSet,
            defaultServer,
            useGlobalBindings,
            bindings,
            routes,
            vpns,
            accessListId: accessList?.id,
            cacheId: cache?.id,
            rateLimitIds: rateLimit?.map(item => item.id) ?? [],
            domainNames: defaultServer ? [] : domainNames,
        }
    }
}

export default new HostConverter()
