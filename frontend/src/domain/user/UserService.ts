import UserGateway from "./UserGateway"
import UserResponse from "./model/UserResponse"
import UserOnboardingStatusResponse from "./model/UserOnboardingStatusResponse"
import { requireNullablePayload, requireSuccessPayload, requireSuccessResponse } from "../../core/apiclient/ApiResponse"
import PageResponse from "../../core/pagination/PageResponse"
import UserRequest from "./model/UserRequest"
import LoginOutcome from "./model/LoginOutcome"
import UserLoginRequest from "./model/UserLoginRequest"
import AuthenticationService from "../../core/authentication/AuthenticationService"
import UserUpdatePasswordRequest from "./model/UserUpdatePasswordRequest"
import UserUpdateProfileRequest from "./model/UserUpdateProfileRequest"
import GenericCreateResponse from "../../core/common/GenericCreateResponse"
import UserTotpEnableResponse from "./model/UserTotpEnableResponse"
import APITokenResponse from "./model/APITokenResponse"
import APITokenRequest from "./model/APITokenRequest"
import APITokenCreatedResponse from "./model/APITokenCreatedResponse"

export default class UserService {
    private readonly gateway: UserGateway

    constructor() {
        this.gateway = new UserGateway()
    }

    async login(username: string, password: string, totp?: string): Promise<LoginOutcome> {
        const request: UserLoginRequest = { username, password, totp }
        const response = await this.gateway.login(request)

        if (response.statusCode >= 200 && response.statusCode <= 299 && response.body?.token) {
            AuthenticationService.setToken(response.body.token)
            return LoginOutcome.SUCCESS
        }

        return (response.body as any)?.reason ?? LoginOutcome.FAILURE
    }

    async logout(): Promise<void> {
        return this.gateway
            .logout()
            .catch(() => undefined)
            .then(() => AuthenticationService.deleteToken())
    }

    async current(): Promise<UserResponse | undefined> {
        return this.gateway
            .getCurrent()
            .then(response => response.body)
            .catch(() => undefined)
    }

    async onboardingStatus(): Promise<UserOnboardingStatusResponse> {
        return this.gateway.getOnboardingStatus().then(requireSuccessPayload)
    }

    async list(pageSize?: number, pageNumber?: number, searchTerms?: string): Promise<PageResponse<UserResponse>> {
        return this.gateway.getPage(pageSize, pageNumber, searchTerms).then(requireSuccessPayload)
    }

    async delete(id: string): Promise<void> {
        return this.gateway.deleteById(id).then(requireSuccessResponse)
    }

    async unlock(id: string): Promise<void> {
        return this.gateway.unlockById(id).then(requireSuccessResponse)
    }

    async getById(id: string): Promise<UserResponse | undefined> {
        return this.gateway.getById(id).then(requireNullablePayload)
    }

    async updateById(id: string, user: UserRequest): Promise<void> {
        return this.gateway.putById(id, user).then(requireSuccessResponse)
    }

    async create(user: UserRequest): Promise<GenericCreateResponse> {
        return this.gateway.post(user).then(requireSuccessPayload)
    }

    async changePassword(request: UserUpdatePasswordRequest): Promise<void> {
        return this.gateway.updatePassword(request).then(requireSuccessResponse)
    }

    async updateProfile(request: UserUpdateProfileRequest): Promise<void> {
        return this.gateway.updateProfile(request).then(requireSuccessResponse)
    }

    async enableTotp(): Promise<UserTotpEnableResponse> {
        return this.gateway.enableTotp().then(requireSuccessPayload)
    }

    async activateTotp(code: string): Promise<void> {
        return this.gateway.activateTotp(code).then(requireSuccessResponse)
    }

    async getTotpStatus(): Promise<boolean> {
        return this.gateway.getTotpStatus().then(response => response.body?.enabled ?? false)
    }

    async disableTotp(): Promise<void> {
        return this.gateway.disableTotp().then(requireSuccessResponse)
    }

    async listTokens(
        pageSize?: number,
        pageNumber?: number,
        searchTerms?: string,
    ): Promise<PageResponse<APITokenResponse>> {
        return this.gateway.listTokens(pageSize, pageNumber, searchTerms).then(requireSuccessPayload)
    }

    async createToken(request: APITokenRequest): Promise<APITokenCreatedResponse> {
        return this.gateway.createToken(request).then(requireSuccessPayload)
    }

    async deleteToken(id: string): Promise<void> {
        return this.gateway.deleteToken(id).then(requireSuccessResponse)
    }
}
