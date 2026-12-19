import type { DatePickerCalendarValue, DateRangePreset } from "../../../../../types/input.props";
import type { InputDatePickerMode } from "../../../../../constants/types/input.datePickerMode";
export interface DatePickerPanelProps {
    mode: InputDatePickerMode;
    month: Date;
    value: DatePickerCalendarValue;
    presets: readonly DateRangePreset[];
    selectedPresetId?: string | undefined;
    monthsVisible: 1 | 2;
    presetListOpen: boolean;
    presetsCollapsible: boolean;
    minDate?: string | undefined;
    maxDate?: string | undefined;
    onMonthChange: (month: Date) => void;
    onDateSelect: (date: string) => void;
    onPresetSelect: (preset: DateRangePreset) => void;
    onPresetListToggle: () => void;
    onApply: () => void;
}
