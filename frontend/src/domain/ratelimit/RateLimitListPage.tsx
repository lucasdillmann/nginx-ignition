import React from "react"
import DataTable, { DataTableColumn } from "../../core/components/datatable/DataTable"
import { Link } from "react-router-dom"
import { DeleteOutlined, EditOutlined } from "@ant-design/icons"
import PageResponse from "../../core/pagination/PageResponse"
import RateLimitService from "./RateLimitService"
import AppShellContext from "../../core/components/shell/AppShellContext"
import RateLimitResponse from "./model/RateLimitResponse"
import { RateUnit } from "./model/RateLimitRequest"
import DeleteRateLimitAction from "./actions/DeleteRateLimitAction"
import AccessControl from "../../core/components/accesscontrol/AccessControl"
import { UserAccessLevel } from "../user/model/UserAccessLevel"
import { isAccessGranted } from "../../core/components/accesscontrol/IsAccessGranted"
import MessageKey from "../../core/i18n/model/MessageKey.generated"
import { I18n, raw } from "../../core/i18n/I18n"
import { themedColors } from "../../core/components/theme/ThemedResources"

export default class RateLimitListPage extends React.PureComponent {
    private readonly service: RateLimitService
    private readonly table: React.RefObject<DataTable<RateLimitResponse> | null>

    constructor(props: any) {
        super(props)
        this.service = new RateLimitService()
        this.table = React.createRef()
    }

    private buildColumns(): DataTableColumn<RateLimitResponse>[] {
        return [
            {
                id: "name",
                description: MessageKey.CommonName,
                renderer: item => item.name,
                minWidth: 200,
            },
            {
                id: "rate",
                description: MessageKey.CommonRateLimit,
                renderer: item => (
                    <>
                        {item.rateLimit} /{" "}
                        <I18n
                            id={
                                item.rateUnit === RateUnit.MINUTE
                                    ? MessageKey.FrontendRatelimitUnitPerMinute
                                    : MessageKey.FrontendRatelimitUnitPerSecond
                            }
                        />
                    </>
                ),
                width: 160,
                minWidth: 120,
            },
            {
                id: "enabled",
                description: MessageKey.CommonEnabled,
                renderer: item => <I18n id={item.enabled ? MessageKey.CommonYes : MessageKey.CommonNo} />,
                width: 120,
                minWidth: 100,
            },
            {
                id: "actions",
                description: raw(""),
                renderer: item => (
                    <>
                        <Link to={`/rate-limits/${item.id}`}>
                            <EditOutlined className="action-icon" />
                        </Link>

                        <Link to="" onClick={() => this.deleteRateLimit(item)}>
                            <DeleteOutlined style={{ color: themedColors().DANGER }} className="action-icon" />
                        </Link>
                    </>
                ),
                width: 112,
                minWidth: 100,
            },
        ]
    }

    private async deleteRateLimit(rateLimit: RateLimitResponse) {
        return DeleteRateLimitAction.execute(rateLimit.id).then(() => this.table.current?.refresh())
    }

    private fetchData(
        pageSize: number,
        pageNumber: number,
        searchTerms?: string,
    ): Promise<PageResponse<RateLimitResponse>> {
        return this.service.list(pageSize, pageNumber, searchTerms)
    }

    componentDidMount() {
        AppShellContext.get().updateConfig({
            title: MessageKey.CommonRateLimitZones,
            subtitle: MessageKey.FrontendRatelimitListSubtitle,
            actions: [
                {
                    description: MessageKey.FrontendRatelimitNewButton,
                    onClick: "/rate-limits/new",
                    disabled: !isAccessGranted(UserAccessLevel.READ_WRITE, permissions => permissions.rateLimits),
                },
            ],
        })
    }

    render() {
        return (
            <AccessControl
                requiredAccessLevel={UserAccessLevel.READ_ONLY}
                permissionResolver={permissions => permissions.rateLimits}
            >
                <DataTable
                    id="rate-limits"
                    ref={this.table}
                    columns={this.buildColumns()}
                    dataProvider={(pageSize, pageNumber, searchTerms) =>
                        this.fetchData(pageSize, pageNumber, searchTerms)
                    }
                    rowKey={item => item.id}
                />
            </AccessControl>
        )
    }
}
