import type React from "react";
import _isNull from "lodash/isNull";
import _isUndefined from "lodash/isUndefined";
import { INPUT_DEFAULT_DEBOUNCE_MS } from "../../../../constants/input.defaults";
import { INPUT_DATE_PICKER_MODE } from "../../../../constants/input.datePickerMode";
import { useInputValues } from "../../../../hooks/useInputValues";
import { getDateInputIsoValueFromTimestamp, getDateInputTimestamp } from "../../../../helpers/dateInput.calendar";
import { getInputNativeProps } from "../../../../helpers/input.nativeProps";
import type { InputRendererProps } from "../../../../templates/inputTemplate/types/inputRenderer.props";
import { DatePicker } from "../datePicker";
import { DATE_RANGE_INPUT_DEFAULT_VALUE } from "./constants/dateRangeInput.defaults";
import { getDateRangeInputProps } from "./helpers/dateRangeInput.props";

export const DateRangeInput: React.FC<InputRendererProps> = (rendererProps) => {
  const { deviceConfig, inputProps, inputRef } = rendererProps;
  const rangeProps = getDateRangeInputProps(inputProps);
  const inputValues = useInputValues({
    debounceMs: rangeProps?.debounceMs ?? INPUT_DEFAULT_DEBOUNCE_MS,
    defaultValue: rangeProps?.defaultValue ?? DATE_RANGE_INPUT_DEFAULT_VALUE,
    isDebounced: rangeProps?.isDebounced,
    onDebouncedValueChange: rangeProps?.onDebouncedValueChange,
    onValueChange: rangeProps?.onValueChange,
    value: rangeProps?.value,
  });

  if (rangeProps === undefined) {
    return null;
  }

  const { maxDate, minDate, onClear, presets } = rangeProps;
  const nativeProps = getInputNativeProps(rangeProps);
  const calendarValue = {
    startDate: _isNull(inputValues.value.startDate) ? null : getDateInputIsoValueFromTimestamp(inputValues.value.startDate),
    endDate: _isNull(inputValues.value.endDate) ? null : getDateInputIsoValueFromTimestamp(inputValues.value.endDate),
    presetId: inputValues.value.presetId,
  };
  const handleDateChange = (nextValue: typeof calendarValue): void => {
    inputValues.setValue({
      startDate: nextValue.startDate === null ? null : getDateInputTimestamp(nextValue.startDate),
      endDate: nextValue.endDate === null ? null : getDateInputTimestamp(nextValue.endDate),
      presetId: nextValue.presetId,
    });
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
      mode={INPUT_DATE_PICKER_MODE.RANGE}
      onClear={handleClear}
      onValueChange={handleDateChange}
      presets={presets}
      value={calendarValue}
    />
  );
};
