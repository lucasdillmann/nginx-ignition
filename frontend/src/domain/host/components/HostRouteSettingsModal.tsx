import { Form, FormItemProps, Input, Modal, Select, Switch, Tabs } from "antd"
import FormLayout from "../../../core/components/form/FormLayout"
import TextArea from "antd/es/input/TextArea"
import React from "react"
import ValidationResult from "../../../core/validation/ValidationResult"
import { Link } from "react-router-dom"
import PaginatedSelect from "../../../core/components/select/PaginatedSelect"
import AccessListResponse from "../../accesslist/model/AccessListResponse"
import PageResponse from "../../../core/pagination/PageResponse"
import AccessListService from "../../accesslist/AccessListService"
import { HostRouteProtocol, HostRouteType } from "../model/HostRequest"
import { HostFormRoute } from "../model/HostFormValues"
import CacheResponse from "../../cache/model/CacheResponse"
import CacheService from "../../cache/CacheService"
import RateLimitService from "../../ratelimit/RateLimitService"
import RateLimitResponse from "../../ratelimit/model/RateLimitResponse"
import HostRouteConditionalConfig from "./HostRouteConditionalConfig"
import { I18n } from "../../../core/i18n/I18n"
import MessageKey from "../../../core/i18n/model/MessageKey.generated"
import { isAccessGranted } from "../../../core/components/accesscontrol/IsAccessGranted"
import { UserAccessLevel } from "../../user/model/UserAccessLevel"

const PROXY_ROUTE_TYPES: HostRouteType[] = [HostRouteType.INTEGRATION, HostRouteType.PROXY]
const ACCESS_LIST_SUPPORTED_ROUTE_TYPES: HostRouteType[] = [
    HostRouteType.INTEGRATION,
    HostRouteType.PROXY,
    HostRouteType.STATIC_FILES,
]
const RATE_LIMIT_SUPPORTED_ROUTE_TYPES: HostRouteType[] = [
    HostRouteType.INTEGRATION,
    HostRouteType.PROXY,
    HostRouteType.STATIC_FILES,
    HostRouteType.EXECUTE_CODE,
]

const HOST_ROUTE_PROTOCOL_OPTIONS_DATA = [
    {
        value: HostRouteProtocol.HTTP_1_1,
        messageKey: MessageKey.FrontendHostComponentsHostroutesettingsProtocolHttp11,
    },
    {
        value: HostRouteProtocol.HTTP_1_0,
        messageKey: MessageKey.FrontendHostComponentsHostroutesettingsProtocolHttp10,
    },
    { value: HostRouteProtocol.GRPC, messageKey: MessageKey.FrontendHostComponentsHostroutesettingsProtocolGrpc },
]

const ItemProps: FormItemProps = {
    labelCol: {
        sm: { span: 8 },
    },
    wrapperCol: {
        sm: { span: 16 },
    },
}

export interface HostRouteSettingsProps {
    open: boolean
    index: number
    route: HostFormRoute
    fieldPath: any
    onClose: () => void
    onCancel: () => void
    validationResult: ValidationResult
}

export default class HostRouteSettingsModal extends React.Component<HostRouteSettingsProps> {
    private readonly accessListService: AccessListService
    private readonly cacheService: CacheService
    private readonly rateLimitService: RateLimitService

    constructor(props: HostRouteSettingsProps) {
        super(props)
        this.accessListService = new AccessListService()
        this.cacheService = new CacheService()
        this.rateLimitService = new RateLimitService()
    }

    private renderAdvancedTab() {
        const { index, validationResult, fieldPath } = this.props
        return (
            <>
                <p>
                    <I18n id={MessageKey.FrontendHostComponentsHostroutesettingsCustomSettingsDescription1} />
                </p>
                <p>
                    <I18n id={MessageKey.FrontendHostComponentsHostroutesettingsCustomSettingsDescription2} />{" "}
                    <Link
                        to="https://nginx.org/en/docs/http/ngx_http_core_module.html#location"
                        target="_blank"
                        rel="noreferrer"
                    >
                        <I18n id={MessageKey.CommonNginxDocLink} />
                    </Link>{" "}
                    <I18n id={MessageKey.FrontendHostComponentsHostroutesettingsCustomSettingsDescription3} />
                </p>

                <Form.Item
                    {...FormLayout.ExpandedLabeledItem}
                    layout="vertical"
                    className="host-form-route-custom-settings"
                    name={[fieldPath, "settings", "custom"]}
                    validateStatus={validationResult.getStatus(`routes[${index}].settings.custom`)}
                    help={validationResult.getMessage(`routes[${index}].settings.custom`)}
                    label={<I18n id={MessageKey.CommonCustomSettings} />}
                    required
                >
                    <TextArea rows={10} />
                </Form.Item>
            </>
        )
    }

    private fetchAccessLists(
        pageSize: number,
        pageNumber: number,
        searchTerms?: string,
    ): Promise<PageResponse<AccessListResponse>> {
        return this.accessListService.list(pageSize, pageNumber, searchTerms)
    }

    private async fetchRateLimits(
        pageSize: number,
        pageNumber: number,
        searchTerms?: string,
    ): Promise<PageResponse<RateLimitResponse>> {
        return this.rateLimitService.list(pageSize, pageNumber, searchTerms, true)
    }

    private fetchCaches(
        pageSize: number,
        pageNumber: number,
        searchTerms?: string,
    ): Promise<PageResponse<CacheResponse>> {
        return this.cacheService.list(pageSize, pageNumber, searchTerms)
    }

    private renderMainTab() {
        const { index, validationResult, fieldPath, route } = this.props

        return (
            <>
                <Form.Item
                    {...ItemProps}
                    name={[fieldPath, "cache"]}
                    validateStatus={validationResult.getStatus(`routes[${index}].cacheId`)}
                    help={validationResult.getMessage(`routes[${index}].cacheId`)}
                    label={<I18n id={MessageKey.CommonCache} />}
                >
                    <PaginatedSelect<CacheResponse>
                        itemDescription={item => item?.name}
                        itemKey={item => item?.id}
                        pageProvider={(pageSize, pageNumber, searchTerms) =>
                            this.fetchCaches(pageSize, pageNumber, searchTerms)
                        }
                        allowEmpty
                        disabled={!isAccessGranted(UserAccessLevel.READ_ONLY, permissions => permissions.caches)}
                    />
                </Form.Item>
                <HostRouteConditionalConfig route={route} types={RATE_LIMIT_SUPPORTED_ROUTE_TYPES}>
                    <Form.Item
                        {...ItemProps}
                        name={[fieldPath, "rateLimit"]}
                        validateStatus={validationResult.getStatus(`routes[${index}].rateLimitIds`)}
                        help={validationResult.getMessage(`routes[${index}].rateLimitIds`)}
                        label={<I18n id={MessageKey.CommonRateLimitZones} />}
                        tooltip={<I18n id={MessageKey.FrontendRatelimitPerContextHelp} />}
                    >
                        <PaginatedSelect<RateLimitResponse>
                            itemDescription={item => item?.name}
                            itemKey={item => item?.id}
                            pageProvider={(pageSize, pageNumber, searchTerms) =>
                                this.fetchRateLimits(pageSize, pageNumber, searchTerms)
                            }
                            multiple
                            allowEmpty
                            disabled={
                                !isAccessGranted(UserAccessLevel.READ_ONLY, permissions => permissions.rateLimits)
                            }
                        />
                    </Form.Item>
                </HostRouteConditionalConfig>
                <HostRouteConditionalConfig route={route} types={ACCESS_LIST_SUPPORTED_ROUTE_TYPES}>
                    <Form.Item
                        {...ItemProps}
                        name={[fieldPath, "accessList"]}
                        validateStatus={validationResult.getStatus(`routes[${index}].accessListId`)}
                        help={validationResult.getMessage(`routes[${index}].accessListId`)}
                        label={<I18n id={MessageKey.CommonAccessList} />}
                    >
                        <PaginatedSelect<AccessListResponse>
                            itemDescription={item => item?.name}
                            itemKey={item => item?.id}
                            pageProvider={(pageSize, pageNumber, searchTerms) =>
                                this.fetchAccessLists(pageSize, pageNumber, searchTerms)
                            }
                            allowEmpty
                            disabled={
                                !isAccessGranted(UserAccessLevel.READ_ONLY, permissions => permissions.accessLists)
                            }
                        />
                    </Form.Item>
                </HostRouteConditionalConfig>
                <HostRouteConditionalConfig route={route} types={[HostRouteType.STATIC_FILES]}>
                    <Form.Item
                        {...ItemProps}
                        name={[fieldPath, "settings", "directoryListingEnabled"]}
                        label={<I18n id={MessageKey.FrontendHostComponentsHostroutesettingsEnableDirectoryListing} />}
                        validateStatus={validationResult.getStatus(`routes[${index}].settings.directoryListingEnabled`)}
                        help={
                            validationResult.getMessage(`routes[${index}].settings.directoryListingEnabled`) ?? (
                                <I18n
                                    id={MessageKey.FrontendHostComponentsHostroutesettingsEnableDirectoryListingHelp}
                                />
                            )
                        }
                        required
                    >
                        <Switch />
                    </Form.Item>
                </HostRouteConditionalConfig>
                <HostRouteConditionalConfig route={route} types={[HostRouteType.STATIC_FILES]}>
                    <Form.Item
                        {...ItemProps}
                        name={[fieldPath, "settings", "indexFile"]}
                        label={<I18n id={MessageKey.FrontendHostComponentsHostroutesettingsIndexFile} />}
                        validateStatus={validationResult.getStatus(`routes[${index}].settings.indexFile`)}
                        help={
                            validationResult.getMessage(`routes[${index}].settings.indexFile`) ?? (
                                <I18n id={MessageKey.FrontendHostComponentsHostroutesettingsIndexFileHelp} />
                            )
                        }
                    >
                        <Input />
                    </Form.Item>
                </HostRouteConditionalConfig>
                <HostRouteConditionalConfig route={route} types={PROXY_ROUTE_TYPES}>
                    <Form.Item
                        {...ItemProps}
                        name={[fieldPath, "settings", "keepOriginalDomainName"]}
                        label={<I18n id={MessageKey.FrontendHostComponentsHostroutesettingsKeepOriginalDomainName} />}
                        validateStatus={validationResult.getStatus(`routes[${index}].settings.keepOriginalDomainName`)}
                        help={
                            validationResult.getMessage(`routes[${index}].settings.keepOriginalDomainName`) ?? (
                                <I18n
                                    id={MessageKey.FrontendHostComponentsHostroutesettingsKeepOriginalDomainNameHelp}
                                />
                            )
                        }
                        required
                    >
                        <Switch />
                    </Form.Item>
                </HostRouteConditionalConfig>
                <HostRouteConditionalConfig route={route} types={PROXY_ROUTE_TYPES}>
                    <Form.Item
                        {...ItemProps}
                        name={[fieldPath, "settings", "proxySslServerName"]}
                        label={<I18n id={MessageKey.FrontendHostComponentsHostroutesettingsProxySslServerName} />}
                        validateStatus={validationResult.getStatus(`routes[${index}].settings.proxySslServerName`)}
                        help={
                            validationResult.getMessage(`routes[${index}].settings.proxySslServerName`) ?? (
                                <I18n id={MessageKey.FrontendHostComponentsHostroutesettingsProxySslServerNameHelp} />
                            )
                        }
                        required
                    >
                        <Switch />
                    </Form.Item>
                </HostRouteConditionalConfig>
                <HostRouteConditionalConfig route={route} types={PROXY_ROUTE_TYPES}>
                    <Form.Item
                        {...ItemProps}
                        name={[fieldPath, "settings", "ignoreSslErrors"]}
                        label={<I18n id={MessageKey.FrontendHostComponentsHostroutesettingsIgnoreSslErrors} />}
                        validateStatus={validationResult.getStatus(`routes[${index}].settings.ignoreSslErrors`)}
                        help={
                            validationResult.getMessage(`routes[${index}].settings.ignoreSslErrors`) ?? (
                                <I18n id={MessageKey.FrontendHostComponentsHostroutesettingsIgnoreSslErrorsHelp} />
                            )
                        }
                        required
                    >
                        <Switch />
                    </Form.Item>
                </HostRouteConditionalConfig>
                <HostRouteConditionalConfig route={route} types={[HostRouteType.INTEGRATION]}>
                    <Form.Item
                        {...ItemProps}
                        name={[fieldPath, "integration", "useHttps"]}
                        label={<I18n id={MessageKey.FrontendHostComponentsHostroutesettingsIntegrationUseHttps} />}
                        validateStatus={validationResult.getStatus(`routes[${index}].integration.useHttps`)}
                        help={
                            validationResult.getMessage(`routes[${index}].integration.useHttps`) ?? (
                                <I18n id={MessageKey.FrontendHostComponentsHostroutesettingsIntegrationUseHttpsHelp} />
                            )
                        }
                        required
                    >
                        <Switch />
                    </Form.Item>
                </HostRouteConditionalConfig>
                <HostRouteConditionalConfig route={route} types={PROXY_ROUTE_TYPES}>
                    <Form.Item
                        {...ItemProps}
                        name={[fieldPath, "protocol"]}
                        label={<I18n id={MessageKey.FrontendHostComponentsHostroutesettingsUpstreamProtocol} />}
                        validateStatus={validationResult.getStatus(`routes[${index}].protocol`)}
                        help={
                            validationResult.getMessage(`routes[${index}].protocol`) ?? (
                                <I18n id={MessageKey.FrontendHostComponentsHostroutesettingsUpstreamProtocolHelp} />
                            )
                        }
                        required
                    >
                        <Select
                            options={HOST_ROUTE_PROTOCOL_OPTIONS_DATA.map(item => ({
                                value: item.value,
                                label: <I18n id={item.messageKey} />,
                            }))}
                        />
                    </Form.Item>
                </HostRouteConditionalConfig>
                <HostRouteConditionalConfig route={route} types={PROXY_ROUTE_TYPES}>
                    <Form.Item
                        {...ItemProps}
                        name={[fieldPath, "settings", "includeForwardHeaders"]}
                        label={<I18n id={MessageKey.FrontendHostComponentsHostroutesettingsIncludeForwardHeaders} />}
                        validateStatus={validationResult.getStatus(`routes[${index}].settings.includeForwardHeaders`)}
                        help={
                            validationResult.getMessage(`routes[${index}].settings.includeForwardHeaders`) ?? (
                                <I18n
                                    id={MessageKey.FrontendHostComponentsHostroutesettingsIncludeForwardHeadersHelp}
                                />
                            )
                        }
                        required
                    >
                        <Switch />
                    </Form.Item>
                </HostRouteConditionalConfig>
            </>
        )
    }

    private tabsDefinitions() {
        return [
            {
                key: "main",
                label: <I18n id={MessageKey.FrontendHostComponentsHostroutesettingsTabMain} />,
                children: this.renderMainTab(),
            },
            {
                key: "advanced",
                label: <I18n id={MessageKey.CommonAdvanced} />,
                children: this.renderAdvancedTab(),
            },
        ]
    }

    render() {
        const { open, onClose, onCancel } = this.props
        return (
            <Modal
                title={<I18n id={MessageKey.FrontendHostComponentsHostroutesettingsTitle} />}
                open={open}
                afterClose={onClose}
                onCancel={onCancel}
                footer={null}
                width={750}
                forceRender
            >
                <Tabs defaultActiveKey="1" items={this.tabsDefinitions()} />
            </Modal>
        )
    }
}
