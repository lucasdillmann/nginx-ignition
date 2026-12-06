import RateLimitRequest from "./model/RateLimitRequest"
import RateLimitResponse from "./model/RateLimitResponse"
import RateLimitFormValues from "./model/RateLimitFormValues"

class RateLimitConverter {
    toRequest(input: RateLimitFormValues): RateLimitRequest {
        return {
            name: input.name,
            enabled: input.enabled,
            dryRun: input.dryRun,
            noDelay: input.noDelay,
            logLevel: input.logLevel,
            trackingMode: input.trackingMode,
            customTrackingKey: input.customTrackingKey?.trim() ? input.customTrackingKey.trim() : undefined,
            rateLimit: input.rateLimit,
            rateUnit: input.rateUnit,
            burst: input.burst,
            zoneSizeMb: input.zoneSizeMb,
            rejectionStatusCode: input.rejectionStatusCode,
        }
    }

    toFormValues(input: RateLimitResponse): RateLimitFormValues {
        return {
            name: input.name,
            enabled: input.enabled,
            dryRun: input.dryRun,
            noDelay: input.noDelay,
            logLevel: input.logLevel,
            trackingMode: input.trackingMode,
            customTrackingKey: input.customTrackingKey ?? "",
            rateLimit: input.rateLimit,
            rateUnit: input.rateUnit,
            burst: input.burst,
            zoneSizeMb: input.zoneSizeMb,
            rejectionStatusCode: input.rejectionStatusCode,
        }
    }
}

export default new RateLimitConverter()
