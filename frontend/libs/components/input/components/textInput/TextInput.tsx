import type React from "react";
import { InputBase } from "../inputBase";
import { InputBaseWrapper } from "../inputBaseWrapper";
import { INPUT_DEFAULT_DEBOUNCE_MS } from "../../constants/input.defaults";
import { INPUT_NATIVE_TYPE_BY_TYPE } from "../../constants/input.nativeType";
import { INPUT_TYPE } from "../../constants/input.type";
import { useInputValues } from "../../hooks/useInputValues";
import { getInputNativeProps } from "../../helpers/input.nativeProps";
import type { InputRendererProps } from "../../templates/inputTemplate/types/inputRenderer.props";
import { getTextInputProps } from "./helpers/textInput.props";

export const TextInput: React.FC<InputRendererProps> = (rendererProps) => {
  const { deviceConfig, inputProps, inputRef } = rendererProps;
  const textProps = getTextInputProps(inputProps);
  const inputValues = useInputValues({
    debounceMs: textProps?.debounceMs ?? INPUT_DEFAULT_DEBOUNCE_MS,
    defaultValue: textProps?.defaultValue ?? "",
    isDebounced: textProps?.isDebounced,
    onDebouncedValueChange: textProps?.onDebouncedValueChange,
    onValueChange: textProps?.onValueChange,
    value: textProps?.value,
  });

  if (textProps === undefined) {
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
    onChange,
    onClear,
    prefix,
    readOnly,
    required,
    size,
    suffix,
    type = INPUT_TYPE.TEXT,
  } = textProps;
  const nativeProps = getInputNativeProps(textProps);
  const handleChange: React.ChangeEventHandler<HTMLInputElement> = (event) => {
    inputValues.setValue(event.currentTarget.value);
    onChange?.(event);
  };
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
      copyValue={copyValue ?? inputValues.value}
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
        onChange={handleChange}
        readOnly={readOnly}
        ref={inputRef}
        required={required}
        type={INPUT_NATIVE_TYPE_BY_TYPE[type]}
        value={inputValues.value}
      />
    </InputBaseWrapper>
  );
};
