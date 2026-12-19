import type React from "react";
import type { ControlSize } from "../../constants/types/controlSize";
import type { INPUT_TYPE } from "../constants/input.type";
import type { StandardInputType } from "../constants/types/input.type";
import type { InputDateRangePreset } from "../constants/types/input.dateRangePreset";
import type { FormattedCurrencyOptions } from "../../../utils/localization/types/getFormattedCurrency";
import type { FormattedNumberOptions } from "../../../utils/localization/types/getFormattedNumber";
export interface PhoneNumberValue {
    countryCode: string;
    value: string;
}
export interface PhoneCountryOption {
    countryCode: string;
    label: string;
}
export interface DateRangeValue {
    startDate: number | null;
    endDate: number | null;
    presetId: InputDateRangePreset;
}
export interface DatePickerCalendarValue {
    startDate: string | null;
    endDate: string | null;
    presetId: InputDateRangePreset;
}
export interface DateRangePreset {
    id: InputDateRangePreset;
    label: string;
    getValue: (today: Date) => Omit<DateRangeValue, "presetId">;
}
export interface InputCommonProps extends Omit<React.ComponentProps<"input">, "defaultValue" | "onChange" | "prefix" | "size" | "type" | "value"> {
    size?: ControlSize;
    invalid?: boolean;
    prefix?: React.ReactNode;
    suffix?: React.ReactNode;
    clearable?: boolean;
    onClear?: () => void;
    copyEnabled?: boolean;
    copyValue?: string | undefined;
    isDebounced?: boolean;
    debounceMs?: number;
}
export interface StandardInputProps extends InputCommonProps {
    type?: StandardInputType;
    value?: string | undefined;
    defaultValue?: string | undefined;
    onChange?: React.ChangeEventHandler<HTMLInputElement> | undefined;
    onValueChange?: ((value: string) => void) | undefined;
    onDebouncedValueChange?: ((value: string) => void) | undefined;
}
export interface NumberInputProps extends InputCommonProps {
    type: typeof INPUT_TYPE.NUMBER;
    value?: number | undefined;
    defaultValue?: number | undefined;
    formatOptions?: Omit<FormattedNumberOptions, "currency" | "locale" | "style"> | undefined;
    onChange?: React.ChangeEventHandler<HTMLInputElement> | undefined;
    onValueChange?: ((value: number | undefined) => void) | undefined;
    onDebouncedValueChange?: ((value: number | undefined) => void) | undefined;
}
export interface CurrencyInputProps extends InputCommonProps {
    type: typeof INPUT_TYPE.CURRENCY;
    currency: string;
    value?: number | undefined;
    defaultValue?: number | undefined;
    formatOptions?: Omit<FormattedCurrencyOptions, "currency" | "locale"> | undefined;
    onChange?: React.ChangeEventHandler<HTMLInputElement> | undefined;
    onValueChange?: ((value: number | undefined) => void) | undefined;
    onDebouncedValueChange?: ((value: number | undefined) => void) | undefined;
}
export interface SecretInputProps extends InputCommonProps {
    type: typeof INPUT_TYPE.SECRET;
    value?: string | undefined;
    defaultValue?: string | undefined;
    onChange?: React.ChangeEventHandler<HTMLInputElement> | undefined;
    onValueChange?: ((value: string) => void) | undefined;
    onDebouncedValueChange?: ((value: string) => void) | undefined;
}
export interface TimeInputProps extends InputCommonProps {
    type: typeof INPUT_TYPE.TIME;
    value?: string | undefined;
    defaultValue?: string | undefined;
    onChange?: React.ChangeEventHandler<HTMLInputElement> | undefined;
    onValueChange?: ((value: string) => void) | undefined;
    onDebouncedValueChange?: ((value: string) => void) | undefined;
}
export interface DateTimeInputProps extends InputCommonProps {
    type: typeof INPUT_TYPE.DATE_TIME;
    value?: number | undefined;
    defaultValue?: number | undefined;
    minDate?: number | undefined;
    maxDate?: number | undefined;
    onValueChange?: ((value: number | undefined) => void) | undefined;
    onDebouncedValueChange?: ((value: number | undefined) => void) | undefined;
}
export interface DateInputProps extends InputCommonProps {
    type: typeof INPUT_TYPE.DATE;
    value?: number | undefined;
    defaultValue?: number | undefined;
    minDate?: number | undefined;
    maxDate?: number | undefined;
    onValueChange?: (value: number | undefined) => void;
    onDebouncedValueChange?: ((value: number | undefined) => void) | undefined;
}
export interface DateRangeInputProps extends InputCommonProps {
    type: typeof INPUT_TYPE.DATE_RANGE;
    value?: DateRangeValue | undefined;
    defaultValue?: DateRangeValue | undefined;
    minDate?: number | undefined;
    maxDate?: number | undefined;
    presets?: readonly DateRangePreset[] | undefined;
    onValueChange?: (value: DateRangeValue) => void;
    onDebouncedValueChange?: ((value: DateRangeValue) => void) | undefined;
}
export interface PhoneNumberInputProps extends InputCommonProps {
    type: typeof INPUT_TYPE.PHONE_NUMBER;
    countryOptions: readonly PhoneCountryOption[];
    value: PhoneNumberValue;
    onValueChange: (value: PhoneNumberValue) => void;
    onChange?: React.ChangeEventHandler<HTMLInputElement> | undefined;
    onDebouncedValueChange?: ((value: PhoneNumberValue) => void) | undefined;
}
export type InputProps = StandardInputProps | NumberInputProps | CurrencyInputProps | SecretInputProps | TimeInputProps | DateTimeInputProps | PhoneNumberInputProps | DateInputProps | DateRangeInputProps;
