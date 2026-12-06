export enum RateUnit {
    SECOND = "SECOND",
    MINUTE = "MINUTE",
}

export enum LogLevel {
    INFO = "INFO",
    NOTICE = "NOTICE",
    WARN = "WARN",
    ERROR = "ERROR",
}

export enum TrackingMode {
    REMOTE_ADDR = "REMOTE_ADDR",
    BINARY_REMOTE_ADDR = "BINARY_REMOTE_ADDR",
    HTTP_X_FORWARDED_FOR = "HTTP_X_FORWARDED_FOR",
    HTTP_X_REAL_IP = "HTTP_X_REAL_IP",
    REMOTE_USER = "REMOTE_USER",
    HTTP_USER_AGENT = "HTTP_USER_AGENT",
    HTTP_COOKIE = "HTTP_COOKIE",
    HTTP_AUTHORIZATION = "HTTP_AUTHORIZATION",
    REQUEST_ID = "REQUEST_ID",
    CUSTOM = "CUSTOM",
}

export default interface RateLimitRequest {
    name: string
    enabled: boolean
    dryRun: boolean
    noDelay: boolean
    logLevel: LogLevel
    trackingMode: TrackingMode
    customTrackingKey?: string
    rateLimit: number
    rateUnit: RateUnit
    burst: number
    zoneSizeMb: number
    rejectionStatusCode: number
}
