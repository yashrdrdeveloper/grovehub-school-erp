import type { DatePickerPanelProps } from "../../types/datePickerPanel.props";
export interface GetDatePickerPanelLayoutInput {
    mode: DatePickerPanelProps["mode"];
    monthsVisible: DatePickerPanelProps["monthsVisible"];
    presetListOpen: boolean;
    presetsCollapsible: boolean;
}
export interface DatePickerPanelLayout {
    calendarColumns: 1 | 2;
    panelClassName: string;
    showPresetView: boolean;
    showSecondMonth: boolean;
}
export type GetDatePickerPanelLayout = (input: GetDatePickerPanelLayoutInput) => DatePickerPanelLayout;
