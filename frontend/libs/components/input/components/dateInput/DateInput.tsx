import type React from "react";
import _isUndefined from "lodash/isUndefined";
import { INPUT_DEFAULT_DEBOUNCE_MS } from "../../constants/input.defaults";
import { INPUT_DATE_PICKER_MODE } from "../../constants/input.datePickerMode";
import { INPUT_DATE_RANGE_PRESET } from "../../constants/input.dateRangePreset";
import { useInputValues } from "../../hooks/useInputValues";
import { getInputNativeProps } from "../../helpers/input.nativeProps";
import { getDateInputIsoValueFromTimestamp, getDateInputTimestamp } from "../../helpers/dateInput.calendar";
import type { InputRendererProps } from "../../templates/inputTemplate/types/inputRenderer.props";
import type { DatePickerCalendarValue } from "../../types/input.props";
import { DatePicker } from "./components/datePicker";
import { getDateInputProps } from "./helpers/dateInput.props";

export const DateInput: React.FC<InputRendererProps> = (rendererProps) => {
  const { deviceConfig, inputProps, inputRef } = rendererProps;
  const dateProps = getDateInputProps(inputProps);
  const inputValues = useInputValues({
    debounceMs: dateProps?.debounceMs ?? INPUT_DEFAULT_DEBOUNCE_MS,
    defaultValue: dateProps?.defaultValue,
    isDebounced: dateProps?.isDebounced,
    onDebouncedValueChange: dateProps?.onDebouncedValueChange,
    onValueChange: dateProps?.onValueChange,
    value: dateProps?.value,
  });

  if (dateProps === undefined) {
    return null;
  }

  const { maxDate, minDate, onClear } = dateProps;
  const nativeProps = getInputNativeProps(dateProps);
  const selectedValue: DatePickerCalendarValue = {
    startDate: _isUndefined(inputValues.value) ? null : getDateInputIsoValueFromTimestamp(inputValues.value),
    endDate: null,
    presetId: INPUT_DATE_RANGE_PRESET.CUSTOM,
  };
  const handleDateChange = (nextValue: DatePickerCalendarValue): void => {
    inputValues.setValue(nextValue.startDate === null ? undefined : getDateInputTimestamp(nextValue.startDate));
  };
  const handleClear = (): void => {
    inputValues.clearValue();
    onClear?.();
  };

  return (
    <DatePicker
      {...nativeProps}
      deviceConfig={deviceConfig}
      inputRef={inputRef}
      maxDate={_isUndefined(maxDate) ? undefined : getDateInputIsoValueFromTimestamp(maxDate)}
      minDate={_isUndefined(minDate) ? undefined : getDateInputIsoValueFromTimestamp(minDate)}
      mode={INPUT_DATE_PICKER_MODE.SINGLE}
      onClear={handleClear}
      onValueChange={handleDateChange}
      value={selectedValue}
    />
  );
};
