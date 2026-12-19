import type { GetDatePickerPanelProps } from "./types/datePicker.props";

export const getDatePickerPanelProps: GetDatePickerPanelProps = (input) => {
  const { deviceConfig, maxDate, minDate, mode, month, values } = input;

  return {
    maxDate,
    minDate,
    mode,
    month,
    monthsVisible: deviceConfig.monthsVisible,
    onApply: values.handleApply,
    onDateSelect: values.handleDateSelect,
    onMonthChange: values.handleMonthChange,
    onPresetListToggle: values.handlePresetListToggle,
    onPresetSelect: values.handlePresetSelect,
    presetListOpen: values.presetListOpen,
    presets: values.panelPresets,
    presetsCollapsible: deviceConfig.presetsCollapsible,
    selectedPresetId: values.selectedPresetId,
    value: values.panelValue,
  };
};
