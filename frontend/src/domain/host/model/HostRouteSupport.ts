import { HostRouteType } from "./HostRequest"

export const PROXY_ROUTE_TYPES: HostRouteType[] = [HostRouteType.INTEGRATION, HostRouteType.PROXY]

export const ACCESS_LIST_SUPPORTED_ROUTE_TYPES: HostRouteType[] = [
    HostRouteType.INTEGRATION,
    HostRouteType.PROXY,
    HostRouteType.STATIC_FILES,
]

export const RATE_LIMIT_SUPPORTED_ROUTE_TYPES: HostRouteType[] = [
    HostRouteType.INTEGRATION,
    HostRouteType.PROXY,
    HostRouteType.STATIC_FILES,
    HostRouteType.EXECUTE_CODE,
]

export const TARGET_URI_SUPPORTED_ROUTE_TYPES: HostRouteType[] = [
    HostRouteType.INTEGRATION,
    HostRouteType.PROXY,
    HostRouteType.REDIRECT,
    HostRouteType.STATIC_FILES,
]

export function supportsAccessList(type: HostRouteType): boolean {
    return ACCESS_LIST_SUPPORTED_ROUTE_TYPES.includes(type)
}

export function supportsRateLimit(type: HostRouteType): boolean {
    return RATE_LIMIT_SUPPORTED_ROUTE_TYPES.includes(type)
}

export function supportsIntegration(type: HostRouteType): boolean {
    return type === HostRouteType.INTEGRATION
}

export function supportsStaticResponse(type: HostRouteType): boolean {
    return type === HostRouteType.STATIC_RESPONSE
}

export function supportsRedirectCode(type: HostRouteType): boolean {
    return type === HostRouteType.REDIRECT
}

export function supportsSourceCode(type: HostRouteType): boolean {
    return type === HostRouteType.EXECUTE_CODE
}

export function supportsTargetUri(type: HostRouteType): boolean {
    return TARGET_URI_SUPPORTED_ROUTE_TYPES.includes(type)
}
