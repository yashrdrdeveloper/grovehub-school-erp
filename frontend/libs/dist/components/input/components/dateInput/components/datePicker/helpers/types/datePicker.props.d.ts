import type { DatePickerProps } from "../../types/datePicker.props";
import type { DatePickerPanelProps } from "../../../datePickerPanel/types/datePickerPanel.props";
import type { DatePickerValues } from "../../hooks/types/useDatePickerValues.props";
import type { DatePickerDeviceConfig } from "../../deviceConfig/config/types/datePicker.deviceConfig";
export interface GetDatePickerPanelPropsInput {
    maxDate: DatePickerProps["maxDate"];
    minDate: DatePickerProps["minDate"];
    mode: DatePickerProps["mode"];
    deviceConfig: DatePickerDeviceConfig;
    month: Date;
    values: DatePickerValues;
}
export type GetDatePickerPanelProps = (input: GetDatePickerPanelPropsInput) => DatePickerPanelProps;
