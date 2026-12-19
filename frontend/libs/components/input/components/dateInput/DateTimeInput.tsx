import type React from "react";
import { InputBaseWrapper } from "../inputBaseWrapper";
import { INPUT_DEFAULT_DEBOUNCE_MS } from "../../constants/input.defaults";
import { useInputValues } from "../../hooks/useInputValues";
import { getInputNativeProps } from "../../helpers/input.nativeProps";
import type { InputRendererProps } from "../../templates/inputTemplate/types/inputRenderer.props";
import { DateTimePicker } from "./components/dateTimePicker";
import { getDateTimePickerDisplayValue } from "./components/dateTimePicker/helpers/dateTimePicker.value";
import { getDateTimeInputProps } from "./helpers/dateInput.props";

export const DateTimeInput: React.FC<InputRendererProps> = (rendererProps) => {
  const { deviceConfig, inputProps, inputRef } = rendererProps;
  const dateTimeProps = getDateTimeInputProps(inputProps);
  const inputValues = useInputValues({
    debounceMs: dateTimeProps?.debounceMs ?? INPUT_DEFAULT_DEBOUNCE_MS,
    defaultValue: dateTimeProps?.defaultValue,
    isDebounced: dateTimeProps?.isDebounced,
    onDebouncedValueChange: dateTimeProps?.onDebouncedValueChange,
    onValueChange: dateTimeProps?.onValueChange,
    value: dateTimeProps?.value,
  });

  if (dateTimeProps === undefined) {
    return null;
  }

  const {
    "aria-invalid": ariaInvalid,
    clearable,
    className,
    copyEnabled,
    copyValue,
    disabled,
    invalid,
    maxDate,
    minDate,
    onClear,
    prefix,
    readOnly,
    required,
    size,
    suffix,
  } = dateTimeProps;
  const nativeProps = getInputNativeProps(dateTimeProps);
  const displayValue = getDateTimePickerDisplayValue(inputValues.value);
  const handleValueChange = (value: number | undefined): void => inputValues.setValue(value);
  const handleClear = (): void => {
    inputValues.clearValue();
    onClear?.();
  };

  return (
    <InputBaseWrapper
      ariaInvalid={ariaInvalid}
      className={className}
      clearable={clearable}
      copyEnabled={copyEnabled}
      copyValue={copyValue ?? displayValue}
      deviceConfig={deviceConfig}
      disabled={disabled}
      invalid={invalid}
      onClear={handleClear}
      prefix={prefix}
      size={size}
      suffix={suffix}
    >
      <DateTimePicker
        {...nativeProps}
        deviceConfig={deviceConfig}
        disabled={disabled}
        maxDate={maxDate}
        minDate={minDate}
        onValueChange={handleValueChange}
        readOnly={readOnly}
        inputRef={inputRef}
        required={required}
        value={inputValues.value}
      />
    </InputBaseWrapper>
  );
};
