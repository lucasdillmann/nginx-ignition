import React from "react"
import PageResponse from "../../pagination/PageResponse"
import { Select } from "antd"
import { InputStatus } from "antd/es/_util/statusUtils"
import Notification from "../notification/Notification"
import { LoadingOutlined } from "@ant-design/icons"
import debounce from "debounce"
import { I18n, I18nMessage } from "../../i18n/I18n"
import MessageKey from "../../i18n/model/MessageKey.generated"

const PAGE_SIZE = 10

const INITIAL_STATE: PaginatedSelectState<any> = {
    data: [],
    firstLoadComplete: false,
    loading: false,
    hasMorePages: true,
    nextPageNumber: 0,
}

interface SelectOption<T> {
    item?: T
    value: string
    label: React.ReactNode
    disabled?: boolean
}

interface PaginatedSelectState<T> {
    data: T[]
    firstLoadComplete: boolean
    loading: boolean
    hasMorePages: boolean
    nextPageNumber: number
    searchTerms?: string
}

interface PaginatedSelectBaseProps<T> {
    placeholder?: I18nMessage
    pageProvider: (pageSize: number, pageNumber: number, searchTerms?: string) => Promise<PageResponse<T>>
    itemKey: (item: T) => string
    itemDescription: (item: T) => React.ReactNode
    disableSearch?: boolean
    disabled?: boolean
    allowEmpty?: boolean
    status?: InputStatus
    autoFocus?: boolean
}

interface PaginatedSelectSingleProps<T> extends PaginatedSelectBaseProps<T> {
    multiple?: false
    value?: T
    onChange?: (selected?: T) => void
}

interface PaginatedSelectMultipleProps<T> extends PaginatedSelectBaseProps<T> {
    multiple: true
    value?: T[]
    onChange?: (selected: T[]) => void
}

export type PaginatedSelectProps<T> = PaginatedSelectSingleProps<T> | PaginatedSelectMultipleProps<T>

export default class PaginatedSelect<T> extends React.Component<PaginatedSelectProps<T>, PaginatedSelectState<T>> {
    constructor(props: PaginatedSelectProps<T>) {
        super(props)
        this.state = {
            ...INITIAL_STATE,
        }
    }

    reset() {
        this.setState(INITIAL_STATE)
    }

    private loadNextPage() {
        const { loading } = this.state
        if (loading) return

        this.setState({ loading: true }, () => this.fetchNextPage())
    }

    private fetchNextPage() {
        const { pageProvider } = this.props
        const { nextPageNumber, searchTerms } = this.state

        pageProvider(PAGE_SIZE, nextPageNumber, searchTerms)
            .then(page => {
                this.setState(current => ({
                    ...current,
                    data: [...current.data, ...page.contents],
                    nextPageNumber: page.pageNumber + 1,
                    hasMorePages: current.data.length + page.contents.length < page.totalItems,
                    loading: false,
                    firstLoadComplete: true,
                }))
            })
            .catch(() => {
                Notification.error(
                    MessageKey.CommonUnableToFetchOptionsTitle,
                    MessageKey.CommonUnableToFetchOptionsDescription,
                )

                this.setState({ loading: false })
            })
    }

    private handleDropdownVisibilityChange(open: boolean) {
        if (!open || this.state.firstLoadComplete) return
        this.loadNextPage()
    }

    private buildOption(item: T): SelectOption<T> {
        const { itemDescription, itemKey } = this.props

        return {
            value: itemKey(item),
            label: itemDescription(item),
            item,
        }
    }

    private buildOptions(): SelectOption<T>[] {
        const { data, loading } = this.state
        const options = data.map(item => this.buildOption(item))

        if (!loading) return options

        const loadingLabel = (
            <>
                <LoadingOutlined style={{ fontSize: 14, marginRight: 8 }} />
                <I18n id={MessageKey.CommonLoading} />
            </>
        )
        return [...options, { value: "", label: loadingLabel, disabled: true }]
    }

    private readonly handleSearch = debounce((searchTerms?: string) => {
        this.setState(
            {
                nextPageNumber: 0,
                loading: true,
                hasMorePages: true,
                data: [],
                searchTerms,
            },
            () => this.fetchNextPage(),
        )
    }, 500)

    private handleScrollEvent(event: React.UIEvent<HTMLDivElement>) {
        const { loading, hasMorePages } = this.state
        if (loading || !hasMorePages) return

        const target = event.target as HTMLDivElement
        if (target.scrollTop + target.offsetHeight === target.scrollHeight) {
            this.loadNextPage()
        }
    }

    componentWillUnmount() {
        this.handleSearch.clear()
    }

    private selectedValue(): SelectOption<T> | SelectOption<T>[] | undefined {
        const { multiple, value } = this.props
        if (multiple === true) return (value ?? []).map(item => this.buildOption(item))

        if (value === undefined || value === null) return undefined
        return this.buildOption(value)
    }

    private handleChange(option: unknown) {
        const { multiple, onChange } = this.props
        if (multiple === true) {
            let options: SelectOption<T>[] = []
            if (Array.isArray(option)) options = option as SelectOption<T>[]
            else if (option) options = [option as SelectOption<T>]

            const items = options.map(selected => selected?.item).filter((item): item is T => item !== undefined)
            onChange?.(items)

            return
        }

        const selected = option as SelectOption<T> | undefined
        onChange?.(selected?.item)
    }

    private handleDeselect() {
        const { multiple, onChange } = this.props
        if (multiple !== true) onChange?.(undefined)
    }

    render() {
        const { allowEmpty, disabled, status, placeholder, disableSearch, autoFocus, multiple } = this.props

        return (
            <Select<SelectOption<T>>
                showSearch={
                    disableSearch !== true
                        ? { onSearch: searchTerms => this.handleSearch(searchTerms), filterOption: false }
                        : false
                }
                placeholder={placeholder ? <I18n id={placeholder} /> : undefined}
                disabled={disabled}
                allowClear={allowEmpty}
                options={this.buildOptions()}
                status={status}
                value={this.selectedValue() as SelectOption<T> | undefined}
                mode={multiple === true ? "multiple" : undefined}
                onChange={(_, option) => this.handleChange(option)}
                onDeselect={() => this.handleDeselect()}
                onPopupScroll={event => this.handleScrollEvent(event)}
                onOpenChange={open => this.handleDropdownVisibilityChange(open)}
                autoFocus={autoFocus}
            />
        )
    }
}
