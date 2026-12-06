import { CertificateResponse } from "../../certificate/model/CertificateResponse"
import {
    HostBindingType,
    HostFeatureSet,
    HostRouteProtocol,
    HostRouteSettings,
    HostRouteSourceCode,
    HostRouteType,
} from "./HostRequest"
import IntegrationOptionResponse from "../../integration/model/IntegrationOptionResponse"
import AccessListResponse from "../../accesslist/model/AccessListResponse"
import IntegrationResponse from "../../integration/model/IntegrationResponse"
import VpnResponse from "../../vpn/model/VpnResponse"
import CacheResponse from "../../cache/model/CacheResponse"
import RateLimitResponse from "../../ratelimit/model/RateLimitResponse"

export interface HostFormBinding {
    type: HostBindingType
    ip: string
    port: number
    certificate?: CertificateResponse
}

export interface HostFormStaticResponse {
    statusCode: number
    payload?: string
    headers?: string
}

export interface HostFormRoute {
    priority: number
    enabled: boolean
    type: HostRouteType
    protocol: HostRouteProtocol
    sourcePath: string
    settings: HostRouteSettings
    targetUri?: string
    response?: HostFormStaticResponse
    integration?: HostFormRouteIntegration
    accessList?: AccessListResponse
    cache?: CacheResponse
    rateLimit?: RateLimitResponse[]
    redirectCode?: number
    sourceCode?: HostRouteSourceCode
}

export interface HostFormRouteIntegration {
    integration: IntegrationResponse
    option: IntegrationOptionResponse
    useHttps: boolean
}

export interface HostFormVpn {
    vpn: VpnResponse
    name: string
    host?: string
    enableHttps?: boolean
    certificate?: CertificateResponse
}

export default interface HostFormValues {
    enabled: boolean
    defaultServer: boolean
    useGlobalBindings: boolean
    domainNames: string[]
    routes: HostFormRoute[]
    bindings: HostFormBinding[]
    vpns: HostFormVpn[]
    featureSet: HostFeatureSet
    accessList?: AccessListResponse
    cache?: CacheResponse
    rateLimit?: RateLimitResponse[]
}
