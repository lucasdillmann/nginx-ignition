import React from "react"
import { navigateTo, routeParams } from "../../core/components/router/AppRouter"
import RateLimitService from "./RateLimitService"
import { Flex, Form, FormInstance, Input, InputNumber, Select, Space, Switch } from "antd"
import Preloader from "../../core/components/preloader/Preloader"
import FormLayout from "../../core/components/form/FormLayout"
import ValidationResult from "../../core/validation/ValidationResult"
import ModalPreloader from "../../core/components/preloader/ModalPreloader"
import Notification from "../../core/components/notification/Notification"
import { UnexpectedResponseError } from "../../core/apiclient/ApiResponse"
import ValidationResultConverter from "../../core/validation/ValidationResultConverter"
import AppShellContext, { ShellAction } from "../../core/components/shell/AppShellContext"
import CommonNotifications from "../../core/components/notification/CommonNotifications"
import EmptyStates from "../../core/components/emptystate/EmptyStates"
import DeleteRateLimitAction from "./actions/DeleteRateLimitAction"
import ReloadNginxAction from "../nginx/actions/ReloadNginxAction"
import RateLimitFormValues from "./model/RateLimitFormValues"
import RateLimitConverter from "./RateLimitConverter"
import { LogLevel, RateUnit, TrackingMode } from "./model/RateLimitRequest"
import { rateLimitFormDefaults } from "./RateLimitFormDefaults"
import { UserAccessLevel } from "../user/model/UserAccessLevel"
import AccessControl from "../../core/components/accesscontrol/AccessControl"
import { isAccessGranted } from "../../core/components/accesscontrol/IsAccessGranted"
import MessageKey from "../../core/i18n/model/MessageKey.generated"
import { I18n } from "../../core/i18n/I18n"
import If from "../../core/components/flowcontrol/If"
import "./RateLimitFormPage.css"

const RATE_UNIT_OPTIONS_DATA = [
    { value: RateUnit.SECOND, messageKey: MessageKey.FrontendRatelimitUnitPerSecond },
    { value: RateUnit.MINUTE, messageKey: MessageKey.FrontendRatelimitUnitPerMinute },
]

const LOG_LEVEL_OPTIONS_DATA = [
    { value: LogLevel.INFO, messageKey: MessageKey.FrontendRatelimitLogLevelInfo },
    { value: LogLevel.NOTICE, messageKey: MessageKey.FrontendRatelimitLogLevelNotice },
    { value: LogLevel.WARN, messageKey: MessageKey.FrontendRatelimitLogLevelWarn },
    { value: LogLevel.ERROR, messageKey: MessageKey.FrontendRatelimitLogLevelError },
]

const TRACKING_MODE_OPTIONS_DATA = [
    { value: TrackingMode.REMOTE_ADDR, messageKey: MessageKey.FrontendRatelimitTrackingRemoteAddr },
    { value: TrackingMode.BINARY_REMOTE_ADDR, messageKey: MessageKey.FrontendRatelimitTrackingBinaryRemoteAddr },
    { value: TrackingMode.HTTP_X_FORWARDED_FOR, messageKey: MessageKey.FrontendRatelimitTrackingHttpXForwardedFor },
    { value: TrackingMode.HTTP_X_REAL_IP, messageKey: MessageKey.FrontendRatelimitTrackingHttpXRealIp },
    { value: TrackingMode.REMOTE_USER, messageKey: MessageKey.FrontendRatelimitTrackingRemoteUser },
    { value: TrackingMode.HTTP_USER_AGENT, messageKey: MessageKey.FrontendRatelimitTrackingHttpUserAgent },
    { value: TrackingMode.HTTP_COOKIE, messageKey: MessageKey.FrontendRatelimitTrackingHttpCookie },
    { value: TrackingMode.HTTP_AUTHORIZATION, messageKey: MessageKey.FrontendRatelimitTrackingHttpAuthorization },
    { value: TrackingMode.REQUEST_ID, messageKey: MessageKey.FrontendRatelimitTrackingRequestId },
    { value: TrackingMode.CUSTOM, messageKey: MessageKey.FrontendRatelimitTrackingCustom },
]

interface RateLimitFormState {
    formValues: RateLimitFormValues
    validationResult: ValidationResult
    loading: boolean
    notFound: boolean
    error?: Error
}

export default class RateLimitFormPage extends React.Component<unknown, RateLimitFormState> {
    private readonly service: RateLimitService
    private readonly saveModal: ModalPreloader
    private readonly formRef: React.RefObject<FormInstance | null>
    private rateLimitId?: string

    constructor(props: any) {
        super(props)
        const rateLimitId = routeParams().id
        this.formRef = React.createRef()
        this.rateLimitId = rateLimitId === "new" ? undefined : rateLimitId
        this.service = new RateLimitService()
        this.saveModal = new ModalPreloader()
        this.state = {
            formValues: rateLimitFormDefaults(),
            validationResult: new ValidationResult(),
            loading: true,
            notFound: false,
        }
    }

    private submit() {
        const { formValues } = this.state
        this.saveModal.show(MessageKey.CommonHangOnTight, {
            id: MessageKey.CommonSavingType,
            params: { type: MessageKey.CommonRateLimitZone },
        })
        this.setState({ validationResult: new ValidationResult() })

        const data = RateLimitConverter.toRequest(formValues)
        const action =
            this.rateLimitId === undefined
                ? this.service.create(data).then(response => this.updateId(response.id))
                : this.service.updateById(this.rateLimitId, data)

        action.then(() => this.handleSuccess()).catch(error => this.handleError(error))
    }

    private updateId(id: string) {
        this.rateLimitId = id
        navigateTo(`/rate-limits/${id}`, true)
        this.updateShellConfig(true)
    }

    private handleSuccess() {
        this.saveModal.close()
        Notification.success(
            { id: MessageKey.CommonTypeSaved, params: { type: MessageKey.CommonRateLimitZone } },
            MessageKey.CommonSuccessMessage,
        )
        ReloadNginxAction.execute()
    }

    private handleError(error: Error) {
        if (error instanceof UnexpectedResponseError) {
            const validationResult = ValidationResultConverter.parse(error.response)
            if (validationResult != null) this.setState({ validationResult })
        }

        this.saveModal.close()
        Notification.error(MessageKey.CommonThatDidntWork, MessageKey.CommonFormCheckMessage)
    }

    private handleChange(newValues: RateLimitFormValues) {
        this.setState({ formValues: newValues })
    }

    private renderForm() {
        const { formValues, validationResult } = this.state

        return (
            <Form<RateLimitFormValues>
                {...FormLayout.FormDefaults}
                ref={this.formRef}
                onValuesChange={(_, formValues) => this.handleChange(formValues)}
                initialValues={formValues}
            >
                <Flex className="ratelimit-form-sections-row">
                    <Flex className="ratelimit-form-section">
                        <h2 className="ratelimit-form-section-name">
                            <I18n id={MessageKey.CommonGeneral} />
                        </h2>
                        <p className="ratelimit-form-section-help-text">
                            <I18n id={MessageKey.FrontendRatelimitSectionGeneralDescription} />
                        </p>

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
                            name="enabled"
                            validateStatus={validationResult.getStatus("enabled")}
                            help={validationResult.getMessage("enabled")}
                            label={<I18n id={MessageKey.CommonEnabled} />}
                            required
                        >
                            <Switch />
                        </Form.Item>
                    </Flex>

                    <Flex className="ratelimit-form-section">
                        <h2 className="ratelimit-form-section-name">
                            <I18n id={MessageKey.FrontendRatelimitSectionBehavior} />
                        </h2>
                        <p className="ratelimit-form-section-help-text">
                            <I18n id={MessageKey.FrontendRatelimitSectionBehaviorDescription} />
                        </p>

                        <Form.Item
                            name="dryRun"
                            validateStatus={validationResult.getStatus("dryRun")}
                            help={validationResult.getMessage("dryRun")}
                            label={<I18n id={MessageKey.FrontendRatelimitDryRun} />}
                            tooltip={<I18n id={MessageKey.FrontendRatelimitDryRunHelp} />}
                            required
                        >
                            <Switch />
                        </Form.Item>

                        <Form.Item
                            name="noDelay"
                            validateStatus={validationResult.getStatus("noDelay")}
                            help={validationResult.getMessage("noDelay")}
                            label={<I18n id={MessageKey.FrontendRatelimitNoDelay} />}
                            tooltip={<I18n id={MessageKey.FrontendRatelimitNoDelayHelp} />}
                            required
                        >
                            <Switch />
                        </Form.Item>

                        <Form.Item
                            name="logLevel"
                            validateStatus={validationResult.getStatus("logLevel")}
                            help={validationResult.getMessage("logLevel")}
                            label={<I18n id={MessageKey.FrontendRatelimitLogLevel} />}
                            required
                        >
                            <Select
                                options={LOG_LEVEL_OPTIONS_DATA.map(item => ({
                                    value: item.value,
                                    label: <I18n id={item.messageKey} />,
                                }))}
                            />
                        </Form.Item>

                        <Form.Item
                            name="rejectionStatusCode"
                            validateStatus={validationResult.getStatus("rejectionStatusCode")}
                            help={validationResult.getMessage("rejectionStatusCode")}
                            label={<I18n id={MessageKey.FrontendRatelimitRejectionStatusCode} />}
                            required
                        >
                            <InputNumber min={400} max={599} style={{ width: "100%" }} />
                        </Form.Item>
                    </Flex>
                </Flex>

                <Flex className="ratelimit-form-section ratelimit-form-section-full">
                    <h2 className="ratelimit-form-section-name">
                        <I18n id={MessageKey.FrontendRatelimitSectionRateLimiting} />
                    </h2>
                    <p className="ratelimit-form-section-help-text">
                        <I18n id={MessageKey.FrontendRatelimitSectionRateLimitingDescription} />
                    </p>

                    <Flex className="ratelimit-form-inner-flex-container">
                        <Flex className="ratelimit-form-inner-flex-container-column ratelimit-form-expanded-label-size">
                            <Form.Item label={<I18n id={MessageKey.FrontendRatelimitRateLimit} />} required>
                                <Space.Compact style={{ width: "100%" }}>
                                    <Form.Item
                                        name="rateLimit"
                                        validateStatus={validationResult.getStatus("rateLimit")}
                                        help={validationResult.getMessage("rateLimit")}
                                        noStyle
                                    >
                                        <InputNumber min={1} style={{ width: "100%" }} />
                                    </Form.Item>
                                    <Form.Item
                                        name="rateUnit"
                                        validateStatus={validationResult.getStatus("rateUnit")}
                                        help={validationResult.getMessage("rateUnit")}
                                        noStyle
                                    >
                                        <Select
                                            options={RATE_UNIT_OPTIONS_DATA.map(item => ({
                                                value: item.value,
                                                label: <I18n id={item.messageKey} />,
                                            }))}
                                        />
                                    </Form.Item>
                                </Space.Compact>
                            </Form.Item>

                            <Form.Item
                                name="burst"
                                validateStatus={validationResult.getStatus("burst")}
                                help={validationResult.getMessage("burst")}
                                label={<I18n id={MessageKey.FrontendRatelimitBurst} />}
                                required
                            >
                                <InputNumber min={0} style={{ width: "100%" }} />
                            </Form.Item>
                        </Flex>

                        <Flex className="ratelimit-form-inner-flex-container-column ratelimit-form-expanded-label-size">
                            <Form.Item label={<I18n id={MessageKey.FrontendRatelimitZoneSizeMb} />} required>
                                <Space.Compact style={{ width: "100%" }}>
                                    <Form.Item
                                        name="zoneSizeMb"
                                        validateStatus={validationResult.getStatus("zoneSizeMb")}
                                        help={validationResult.getMessage("zoneSizeMb")}
                                        noStyle
                                    >
                                        <InputNumber min={1} style={{ width: "100%" }} />
                                    </Form.Item>
                                    <Space.Addon>
                                        <I18n id={MessageKey.CommonUnitMb} />
                                    </Space.Addon>
                                </Space.Compact>
                            </Form.Item>

                            <Form.Item
                                name="trackingMode"
                                validateStatus={validationResult.getStatus("trackingMode")}
                                help={validationResult.getMessage("trackingMode")}
                                label={<I18n id={MessageKey.FrontendRatelimitTrackingMode} />}
                                required
                            >
                                <Select
                                    options={TRACKING_MODE_OPTIONS_DATA.map(item => ({
                                        value: item.value,
                                        label: <I18n id={item.messageKey} />,
                                    }))}
                                />
                            </Form.Item>

                            <If condition={formValues.trackingMode === TrackingMode.CUSTOM}>
                                <Form.Item
                                    name="customTrackingKey"
                                    validateStatus={validationResult.getStatus("customTrackingKey")}
                                    help={validationResult.getMessage("customTrackingKey")}
                                    label={<I18n id={MessageKey.FrontendRatelimitCustomTrackingKey} />}
                                    required
                                >
                                    <Input />
                                </Form.Item>
                            </If>
                        </Flex>
                    </Flex>
                </Flex>
            </Form>
        )
    }

    private async delete() {
        if (this.rateLimitId === undefined) return

        return DeleteRateLimitAction.execute(this.rateLimitId).then(() => navigateTo("/rate-limits"))
    }

    private updateShellConfig(enableActions: boolean) {
        if (!isAccessGranted(UserAccessLevel.READ_WRITE, permissions => permissions.rateLimits)) {
            enableActions = false
        }

        const actions: ShellAction[] = [
            {
                description: MessageKey.CommonSave,
                disabled: !enableActions,
                onClick: () => this.submit(),
            },
        ]

        if (this.rateLimitId !== undefined)
            actions.unshift({
                description: MessageKey.CommonDelete,
                disabled: !enableActions,
                color: "danger",
                onClick: () => this.delete(),
            })

        AppShellContext.get().updateConfig({
            title: MessageKey.FrontendRatelimitFormTitle,
            subtitle: MessageKey.FrontendRatelimitFormSubtitle,
            actions,
        })
    }

    componentDidMount() {
        if (this.rateLimitId === undefined) {
            this.setState({ loading: false })
            this.updateShellConfig(true)
            return
        }

        this.service
            .getById(this.rateLimitId!!)
            .then(rateLimitDetails => {
                if (rateLimitDetails === undefined) this.setState({ loading: false, notFound: true })
                else {
                    this.setState({ loading: false, formValues: RateLimitConverter.toFormValues(rateLimitDetails) })
                    this.updateShellConfig(true)
                }
            })
            .catch(error => {
                CommonNotifications.failedToFetch()
                this.setState({ loading: false, error })
            })

        this.updateShellConfig(false)
    }

    render() {
        const { loading, notFound, error } = this.state

        if (error !== undefined) return EmptyStates.FailedToFetch
        if (notFound) return EmptyStates.NotFound
        if (loading) return <Preloader loading />

        return (
            <AccessControl
                requiredAccessLevel={UserAccessLevel.READ_ONLY}
                permissionResolver={permissions => permissions.rateLimits}
            >
                {this.renderForm()}
            </AccessControl>
        )
    }
}
