import type { DateRangePreset, DatePickerCalendarValue } from "../../../../../../types/input.props";
import type { InputDatePickerMode } from "../../../../../../constants/types/input.datePickerMode";
export interface UseDatePickerValuesInput {
    mode: InputDatePickerMode;
    presets: readonly DateRangePreset[];
    value: DatePickerCalendarValue;
    onValueChange: (value: DatePickerCalendarValue) => void;
}
export interface DatePickerValues {
    open: boolean;
    month: Date;
    panelValue: DatePickerCalendarValue;
    panelPresets: readonly DateRangePreset[];
    presetListOpen: boolean;
    selectedPresetId: string | undefined;
    handleApply: () => void;
    handleDateSelect: (date: string) => void;
    handleOpenChange: (open: boolean) => void;
    handlePresetListToggle: () => void;
    handlePresetSelect: (preset: DateRangePreset) => void;
    handleMonthChange: (month: Date) => void;
}
export type UseDatePickerValues = (input: UseDatePickerValuesInput) => DatePickerValues;
