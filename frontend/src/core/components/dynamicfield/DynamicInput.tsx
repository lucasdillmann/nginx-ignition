import React from "react"
import { Form, Input, Select, Switch, Upload } from "antd"
import ValidationResult from "../../validation/ValidationResult"
import TextArea from "antd/es/input/TextArea"
import { PlusOutlined } from "@ant-design/icons"
import Password from "antd/es/input/Password"
import DynamicField, { DynamicFieldType } from "../../dynamicfield/DynamicField"
import { I18n } from "../../i18n/I18n"
import MessageKey from "../../i18n/model/MessageKey.generated"

export interface DynamicFieldProps {
    dataField?: string
    formValues: Record<string, any>
    validationResult: ValidationResult
    field: DynamicField
}

export default class DynamicInput extends React.Component<DynamicFieldProps> {
    private readonly qualifiedId: string
    private readonly dataField: string

    constructor(props: DynamicFieldProps) {
        super(props)
        this.dataField = props.dataField ?? "parameters"
        this.qualifiedId = `${this.dataField}.${props.field.id}`
    }

    private initialValue() {
        const { formValues, field } = this.props
        const { id, defaultValue } = field
        return formValues[this.dataField]?.[id] ?? defaultValue
    }

    private evaluateConditions() {
        const { formValues, field } = this.props
        const { conditions } = field

        if (!Array.isArray(conditions) || conditions.length === 0) return true

        if (formValues[this.dataField] === undefined) return false

        for (const condition of conditions) {
            const { parentField, value } = condition
            if (formValues[this.dataField][parentField] !== value) return false
        }

        return true
    }

    private renderBoolean() {
        return <Switch />
    }

    private renderSingleLineText() {
        const {
            field: { sensitive },
        } = this.props
        if (sensitive) return <Password />
        else return <Input />
    }

    private renderMultiLineText() {
        return <TextArea rows={4} />
    }

    private renderEnum() {
        const { field } = this.props
        const options = field.enumOptions.map(option => ({
            value: option.id,
            label: option.description,
        }))

        return <Select options={options} showSearch />
    }

    private renderFileUpload() {
        return (
            <Upload type="drag" maxCount={1} beforeUpload={() => false}>
                <button style={{ border: 0, background: "none", color: "inherit" }} type="button">
                    <PlusOutlined style={{ color: "inherit" }} />
                    <div style={{ marginTop: 8, color: "inherit" }}>
                        <I18n id={MessageKey.FrontendComponentsDynamicfieldSelectOrDropFile} />
                    </div>
                </button>
            </Upload>
        )
    }

    render() {
        if (!this.evaluateConditions()) return undefined

        const { field, validationResult } = this.props
        let inputComponent: any

        switch (field.type) {
            case DynamicFieldType.BOOLEAN:
                inputComponent = this.renderBoolean()
                break
            case DynamicFieldType.EMAIL:
            case DynamicFieldType.PATH:
            case DynamicFieldType.SINGLE_LINE_TEXT:
            case DynamicFieldType.SOCKET_ADDRESS:
            case DynamicFieldType.URL:
                inputComponent = this.renderSingleLineText()
                break
            case DynamicFieldType.MULTI_LINE_TEXT:
                inputComponent = this.renderMultiLineText()
                break
            case DynamicFieldType.FILE:
                inputComponent = this.renderFileUpload()
                break
            case DynamicFieldType.ENUM:
                inputComponent = this.renderEnum()
                break
        }

        return (
            <Form.Item
                name={[this.dataField, field.id]}
                initialValue={this.initialValue()}
                validateStatus={validationResult.getStatus(this.qualifiedId)}
                help={validationResult.getMessage(this.qualifiedId) ?? field.helpText}
                label={field.description}
                required={field.required}
            >
                {inputComponent}
            </Form.Item>
        )
    }
}
