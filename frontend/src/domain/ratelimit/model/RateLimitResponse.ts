import RateLimitRequest from "./RateLimitRequest"

export default interface RateLimitResponse extends RateLimitRequest {
    id: string
}
