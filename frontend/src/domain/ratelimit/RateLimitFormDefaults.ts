import RateLimitFormValues from "./model/RateLimitFormValues"
import { LogLevel, RateUnit, TrackingMode } from "./model/RateLimitRequest"

export function rateLimitFormDefaults(): RateLimitFormValues {
    return {
        name: "",
        enabled: true,
        dryRun: false,
        noDelay: false,
        logLevel: LogLevel.WARN,
        trackingMode: TrackingMode.BINARY_REMOTE_ADDR,
        customTrackingKey: "",
        rateLimit: 10,
        rateUnit: RateUnit.SECOND,
        burst: 0,
        zoneSizeMb: 10,
        rejectionStatusCode: 429,
    }
}
