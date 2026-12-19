import type React from "react";
import type { InputTemplateDeviceConfig } from "../../../../../templates/inputTemplate/helpers/deviceConfig/config/types/inputTemplate.deviceConfig";
import type { DatePickerCalendarValue, DateRangePreset, InputCommonProps } from "../../../../../types/input.props";
import type { InputDatePickerMode } from "../../../../../constants/types/input.datePickerMode";
export interface DatePickerProps extends InputCommonProps {
    mode: InputDatePickerMode;
    value: DatePickerCalendarValue;
    deviceConfig: InputTemplateDeviceConfig;
    inputRef: React.ForwardedRef<HTMLInputElement>;
    presets?: readonly DateRangePreset[] | undefined;
    minDate?: string | undefined;
    maxDate?: string | undefined;
    onValueChange: (value: DatePickerCalendarValue) => void;
}
