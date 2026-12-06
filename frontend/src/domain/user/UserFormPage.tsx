import React from "react"
import { navigateTo, routeParams } from "../../core/components/router/AppRouter"
import UserRequest from "./model/UserRequest"
import UserService from "./UserService"
import { Alert, Form, Input, Segmented, Switch } from "antd"
import Preloader from "../../core/components/preloader/Preloader"
import FormLayout from "../../core/components/form/FormLayout"
import ValidationResult from "../../core/validation/ValidationResult"
import Password from "antd/es/input/Password"
import ModalPreloader from "../../core/components/preloader/ModalPreloader"
import Notification from "../../core/components/notification/Notification"
import { UnexpectedResponseError } from "../../core/apiclient/ApiResponse"
import ValidationResultConverter from "../../core/validation/ValidationResultConverter"
import UserResponse, { UserLock } from "./model/UserResponse"
import AppShellContext, { ShellAction } from "../../core/components/shell/AppShellContext"
import DeleteUserAction from "./actions/DeleteUserAction"
import UnlockUserAction from "./actions/UnlockUserAction"
import MessageKey from "../../core/i18n/model/MessageKey.generated"
import AppContext from "../../core/components/context/AppContext"
import CommonNotifications from "../../core/components/notification/CommonNotifications"
import EmptyStates from "../../core/components/emptystate/EmptyStates"
import { UserPermissionToggle } from "./components/permissions/UserPermissionToggle"
import { UserAccessLevel } from "./model/UserAccessLevel"
import AccessDeniedPage from "../../core/components/accesscontrol/AccessDeniedPage"
import { isAccessGranted } from "../../core/components/accesscontrol/IsAccessGranted"
import { I18n } from "../../core/i18n/I18n"
import { formatDateTime } from "../../core/i18n/I18nDateTime"
import If from "../../core/components/flowcontrol/If"
import UserConfirmation from "../../core/components/confirmation/UserConfirmation"

interface UserFormState {
    formValues: UserRequest
    validationResult: ValidationResult
    loading: boolean
    notFound: boolean
    lock?: UserLock
    error?: Error
}

export default class UserFormPage extends React.Component<unknown, UserFormState> {
    private readonly service: UserService
    private readonly saveModal: ModalPreloader
    private userId?: string

    constructor(props: any) {
        super(props)
        const userId = routeParams().id
        this.userId = userId === "new" ? undefined : userId
        this.service = new UserService()
        this.saveModal = new ModalPreloader()
        this.state = {
            formValues: {
                name: "",
                enabled: true,
                username: "",
                permissions: {
                    hosts: UserAccessLevel.READ_WRITE,
                    streams: UserAccessLevel.READ_WRITE,
                    certificates: UserAccessLevel.READ_WRITE,
                    logs: UserAccessLevel.READ_ONLY,
                    integrations: UserAccessLevel.READ_WRITE,
                    accessLists: UserAccessLevel.READ_WRITE,
                    settings: UserAccessLevel.READ_WRITE,
                    users: UserAccessLevel.READ_WRITE,
                    nginxServer: UserAccessLevel.READ_WRITE,
                    exportData: UserAccessLevel.READ_ONLY,
                    vpns: UserAccessLevel.READ_WRITE,
                    caches: UserAccessLevel.READ_WRITE,
                    trafficStats: UserAccessLevel.READ_ONLY,
                    rateLimits: UserAccessLevel.READ_WRITE,
                },
            },
            validationResult: new ValidationResult(),
            loading: true,
            notFound: false,
        }
    }

    private submit() {
        const { formValues } = this.state
        this.saveModal.show(MessageKey.CommonHangOnTight, {
            id: MessageKey.CommonSavingType,
            params: { type: MessageKey.CommonUser },
        })
        this.setState({ validationResult: new ValidationResult() })

        const action =
            this.userId === undefined
                ? this.service.create(formValues).then(response => this.updateId(response.id))
                : this.service.updateById(this.userId, formValues)

        action
            .then(() => this.handleSuccess())
            .catch(error => this.handleError(error))
            .then(() => this.saveModal.close())
    }

    private updateId(id: string) {
        this.userId = id
        navigateTo(`/users/${id}`, true)
        this.updateShellConfig(true)
    }

    private handleSuccess() {
        Notification.success(
            { id: MessageKey.CommonTypeSaved, params: { type: MessageKey.CommonUser } },
            MessageKey.CommonSuccessMessage,
        )
    }

    private handleError(error: Error) {
        if (error instanceof UnexpectedResponseError) {
            const validationResult = ValidationResultConverter.parse(error.response)
            if (validationResult != null) this.setState({ validationResult })
        }

        Notification.error(MessageKey.CommonThatDidntWork, MessageKey.CommonFormCheckMessage)
    }

    private passwordHelpText() {
        return this.userId === undefined ? undefined : <I18n id={MessageKey.FrontendUserFormPasswordHelp} />
    }

    private renderLockWarning(): React.ReactNode {
        const { lock } = this.state
        if (lock == null) return null

        return (
            <Alert
                type="warning"
                showIcon
                title={<I18n id={MessageKey.FrontendUserLockedTitle} />}
                description={
                    <I18n
                        id={{
                            id: MessageKey.FrontendUserLockedDescription,
                            params: { attempts: lock.attempts, date: formatDateTime(lock.until) },
                        }}
                    />
                }
                style={{ marginBottom: 16 }}
            />
        )
    }

    private renderForm() {
        const { validationResult, formValues } = this.state

        return (
            <>
                {this.renderLockWarning()}
                <Form<UserRequest>
                    {...FormLayout.FormDefaults}
                    onValuesChange={(_, formValues) =>
                        this.setState(({ formValues: prev }) => ({
                            formValues: {
                                ...prev,
                                ...formValues,
                                permissions: { ...prev.permissions, ...formValues.permissions },
                            },
                        }))
                    }
                    initialValues={formValues}
                >
                    <Form.Item
                        name="enabled"
                        validateStatus={validationResult.getStatus("enabled")}
                        help={validationResult.getMessage("enabled")}
                        label={<I18n id={MessageKey.CommonEnabled} />}
                        required
                    >
                        <Switch />
                    </Form.Item>
                    <Form.Item
                        name="name"
                        validateStatus={validationResult.getStatus("name")}
                        help={validationResult.getMessage("name")}
                        label={<I18n id={MessageKey.CommonName} />}
                        required
                    >
                        <Input />
                    </Form.Item>
                    <Form.Item
                        name="username"
                        validateStatus={validationResult.getStatus("username")}
                        help={validationResult.getMessage("username")}
                        label={<I18n id={MessageKey.CommonUsername} />}
                        required
                    >
                        <Input />
                    </Form.Item>
                    <If condition={formValues.totpEnabled!}>
                        <Form.Item
                            label={<I18n id={MessageKey.CommonTwoFactorAuthentication} />}
                            validateStatus={validationResult.getStatus("removeTotp")}
                            help={validationResult.getMessage("removeTotp")}
                            required
                        >
                            <Segmented
                                options={[
                                    { label: <I18n id={MessageKey.CommonKeepEnabled} />, value: "keep" },
                                    { label: <I18n id={MessageKey.CommonRemove} />, value: "disable" },
                                ]}
                                value={formValues.removeTotp ? "disable" : "keep"}
                                onChange={value => this.handleTotpChange(value as string)}
                            />
                        </Form.Item>
                    </If>
                    <Form.Item
                        name="password"
                        validateStatus={validationResult.getStatus("password")}
                        help={validationResult.getMessage("password") ?? this.passwordHelpText()}
                        label={<I18n id={MessageKey.CommonPassword} />}
                        required={this.userId === undefined}
                    >
                        <Password />
                    </Form.Item>
                    <Form.Item label={<I18n id={MessageKey.FrontendUserFormPermissions} />} required>
                        <UserPermissionToggle id="hosts" label={MessageKey.CommonHosts} />
                        <UserPermissionToggle id="streams" label={MessageKey.CommonStreams} />
                        <UserPermissionToggle id="certificates" label={MessageKey.CommonSslCertificates} />
                        <UserPermissionToggle id="integrations" label={MessageKey.CommonIntegrations} />
                        <UserPermissionToggle id="vpns" label={MessageKey.CommonVpns} />
                        <UserPermissionToggle id="caches" label={MessageKey.CommonCacheConfigurations} />
                        <UserPermissionToggle id="accessLists" label={MessageKey.CommonAccessLists} />
                        <UserPermissionToggle id="rateLimits" label={MessageKey.CommonRateLimits} />
                        <UserPermissionToggle id="settings" label={MessageKey.CommonSettings} />
                        <UserPermissionToggle id="users" label={MessageKey.CommonUsers} />
                        <UserPermissionToggle id="logs" label={MessageKey.CommonLogs} disableReadWrite />
                        <UserPermissionToggle
                            id="trafficStats"
                            label={MessageKey.CommonTrafficStats}
                            disableReadWrite
                        />
                        <UserPermissionToggle
                            id="exportData"
                            label={MessageKey.CommonExportAndBackup}
                            disableReadWrite
                        />
                        <UserPermissionToggle
                            id="nginxServer"
                            label={MessageKey.FrontendUserFormPermissionsNginxServer}
                            disableNoAccess
                        />
                    </Form.Item>
                </Form>
            </>
        )
    }

    private convertToUserRequest(response: UserResponse): UserRequest {
        const { enabled, name, username, permissions, totpEnabled } = response
        return { enabled, name, username, permissions, totpEnabled, removeTotp: false }
    }

    private handleTotpChange(value: string) {
        const { formValues } = this.state
        const apply = () => this.setState({ formValues: { ...formValues, removeTotp: value === "disable" } })

        if (value !== "disable") apply()
        else UserConfirmation.ask(MessageKey.FrontendUserDisableTotpConfirmation).then(apply)
    }

    private async delete() {
        if (this.userId === undefined) return

        return DeleteUserAction.execute(this.userId).then(() => navigateTo("/users"))
    }

    private async unlock() {
        if (this.userId === undefined) return

        return UnlockUserAction.execute(this.userId).then(success => {
            if (!success) return

            this.setState({ lock: undefined })
            this.updateShellConfig(true, false)
        })
    }

    private updateShellConfig(enableActions: boolean, locked: boolean = false) {
        if (!isAccessGranted(UserAccessLevel.READ_WRITE, permissions => permissions.users)) {
            enableActions = false
        }

        const actions: ShellAction[] = [
            {
                description: MessageKey.CommonSave,
                disabled: !enableActions,
                onClick: () => this.submit(),
            },
        ]

        if (locked)
            actions.unshift({
                description: MessageKey.CommonUnlock,
                disabled: !enableActions,
                onClick: () => this.unlock(),
            })

        if (this.userId !== undefined)
            actions.unshift({
                description: MessageKey.CommonDelete,
                disabled: !enableActions || this.userId === AppContext.get().user?.id,
                color: "danger",
                onClick: () => this.delete(),
            })

        AppShellContext.get().updateConfig({
            title: MessageKey.FrontendUserFormTitle,
            subtitle: MessageKey.FrontendUserFormSubtitle,
            actions,
        })
    }

    componentDidMount() {
        if (this.userId === undefined) {
            this.setState({ loading: false })
            this.updateShellConfig(true)
            return
        }

        this.service
            .getById(this.userId!!)
            .then(userDetails => {
                if (userDetails === undefined) this.setState({ loading: false, notFound: true })
                else {
                    this.setState({
                        loading: false,
                        formValues: this.convertToUserRequest(userDetails),
                        lock: userDetails.lock,
                    })
                    this.updateShellConfig(true, userDetails.lock != null)
                }
            })
            .catch(error => {
                CommonNotifications.failedToFetch()
                this.setState({ loading: false, error })
            })

        this.updateShellConfig(false)
    }

    render() {
        if (!isAccessGranted(UserAccessLevel.READ_ONLY, permissions => permissions.users)) {
            return <AccessDeniedPage />
        }

        const { loading, notFound, error } = this.state

        if (error !== undefined) return EmptyStates.FailedToFetch
        if (notFound) return EmptyStates.NotFound
        if (loading) return <Preloader loading />

        return this.renderForm()
    }
}
