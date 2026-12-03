import UserPermissions from "./UserPermissions"

export interface UserLock {
    attempts: number
    until: string
}

export default interface UserResponse {
    id: string
    enabled: boolean
    name: string
    username: string
    permissions: UserPermissions
    totpEnabled: boolean
    lock?: UserLock
}
