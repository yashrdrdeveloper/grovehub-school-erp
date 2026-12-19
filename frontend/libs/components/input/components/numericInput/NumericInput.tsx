import type React from "react";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { INPUT_DEFAULT_DEBOUNCE_MS } from "../../constants/input.defaults";
import { INPUT_NATIVE_TEXT_TYPE } from "../../constants/input.nativeType";
import { getInputNativeProps } from "../../helpers/input.nativeProps";
import { useInputValues } from "../../hooks/useInputValues";
import { formatNumericInputTypingValue, formatNumericInputValue, getNumericInputCopyValue, parseNumericInputValue } from "./helpers/numericInput.value";
import { InputBase } from "../inputBase";
import { InputBaseWrapper } from "../inputBaseWrapper";
import type { NumericInputProps } from "./types/numericInput.props";

export const NumericInput: React.FC<NumericInputProps> = (props) => {
  const { deviceConfig, formatValue, inputProps, inputRef } = props;
  const {
    "aria-invalid": ariaInvalid,
    clearable,
    className,
    copyEnabled,
    copyValue,
    debounceMs = INPUT_DEFAULT_DEBOUNCE_MS,
    defaultValue,
    disabled,
    isDebounced,
    invalid,
    onChange,
    onClear,
    onDebouncedValueChange,
    onValueChange,
    prefix,
    readOnly,
    required,
    size,
    suffix,
    value,
  } = inputProps;
  const inputValues = useInputValues<number | undefined>({
    debounceMs,
    defaultValue,
    isDebounced,
    onDebouncedValueChange,
    onValueChange,
    value,
  });
  const [focused, setFocused] = useState(false);
  const [displayValue, setDisplayValue] = useState(() => formatNumericInputValue(inputValues.value, formatValue));
  const inputElementRef = useRef<HTMLInputElement | null>(null);
  const moveCaretToEndRef = useRef(false);
  const nativeProps = getInputNativeProps(inputProps);

  useEffect(() => {
    if (!focused) setDisplayValue(formatNumericInputValue(inputValues.value, formatValue));
  }, [focused, formatValue, inputValues.value]);

  useLayoutEffect(() => {
    if (!focused || !moveCaretToEndRef.current) return;
    const inputElement = inputElementRef.current;
    if (inputElement !== null) inputElement.setSelectionRange(displayValue.length, displayValue.length);
    moveCaretToEndRef.current = false;
  }, [displayValue, focused]);

  const setInputElementRef: React.RefCallback<HTMLInputElement> = (element) => {
    inputElementRef.current = element;
    if (typeof inputRef === "function") inputRef(element);
    else if (inputRef !== null) inputRef.current = element;
  };

  const handleChange: React.ChangeEventHandler<HTMLInputElement> = (event) => {
    const nextDisplayValue = event.currentTarget.value;
    const nextValue = parseNumericInputValue(nextDisplayValue);
    const nextFormattedValue = formatNumericInputTypingValue(nextValue, nextDisplayValue, formatValue);

    moveCaretToEndRef.current = true;
    setDisplayValue(nextFormattedValue);
    inputValues.setValue(nextValue);
    onChange?.(event);
  };
  const handleFocus: React.FocusEventHandler<HTMLInputElement> = () => {
    setFocused(true);
    moveCaretToEndRef.current = true;
  };
  const handleBlur: React.FocusEventHandler<HTMLInputElement> = () => {
    setFocused(false);
    setDisplayValue(formatNumericInputValue(parseNumericInputValue(displayValue), formatValue));
  };
  const handleClear = (): void => {
    inputValues.clearValue();
    setDisplayValue(formatNumericInputValue(defaultValue, formatValue));
    onClear?.();
  };

  return (
    <InputBaseWrapper
      ariaInvalid={ariaInvalid}
      className={className}
      clearable={clearable}
      copyEnabled={copyEnabled}
      copyValue={copyValue ?? getNumericInputCopyValue(inputValues.value)}
      deviceConfig={deviceConfig}
      disabled={disabled}
      invalid={invalid}
      onClear={handleClear}
      prefix={prefix}
      size={size}
      suffix={suffix}
    >
      <InputBase
        {...nativeProps}
        aria-invalid={ariaInvalid}
        className={deviceConfig.fieldClassName}
        disabled={disabled}
        inputMode="decimal"
        onBlur={handleBlur}
        onChange={handleChange}
        onFocus={handleFocus}
        readOnly={readOnly}
        ref={setInputElementRef}
        required={required}
        type={INPUT_NATIVE_TEXT_TYPE}
        value={displayValue}
      />
    </InputBaseWrapper>
  );
};

