import { useState } from "react";
import type React from "react";
import { InputBase } from "../inputBase";
import { InputBaseWrapper } from "../inputBaseWrapper";
import { INPUT_DEFAULT_DEBOUNCE_MS } from "../../constants/input.defaults";
import { useInputValues } from "../../hooks/useInputValues";
import { getInputNativeProps } from "../../helpers/input.nativeProps";
import type { InputRendererProps } from "../../templates/inputTemplate/types/inputRenderer.props";
import { SecretToggle } from "./components/secretToggle";
import { getSecretInputProps } from "./helpers/secretInput.props";

export const SecretInput: React.FC<InputRendererProps> = (rendererProps) => {
  const { deviceConfig, inputProps, inputRef } = rendererProps;
  const secretProps = getSecretInputProps(inputProps);
  const inputValues = useInputValues({
    debounceMs: secretProps?.debounceMs ?? INPUT_DEFAULT_DEBOUNCE_MS,
    defaultValue: secretProps?.defaultValue ?? "",
    isDebounced: secretProps?.isDebounced,
    onDebouncedValueChange: secretProps?.onDebouncedValueChange,
    onValueChange: secretProps?.onValueChange,
    value: secretProps?.value,
  });
  const [visible, setVisible] = useState(false);

  if (secretProps === undefined) {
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
  } = secretProps;
  const nativeProps = getInputNativeProps(secretProps);
  const inputType = getSecretInputNativeType(visible);
  const handleChange: React.ChangeEventHandler<HTMLInputElement> = (event) => {
    inputValues.setValue(event.currentTarget.value);
    onChange?.(event);
  };
  const handleClear = (): void => {
    inputValues.clearValue();
    onClear?.();
  };
  const handleToggle = (): void => setVisible((currentVisible) => !currentVisible);
  const secretSuffix = (
    <>
      {suffix}
      <SecretToggle onToggle={handleToggle} visible={visible} />
    </>
  );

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
      suffix={secretSuffix}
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
        type={inputType}
        value={inputValues.value}
      />
    </InputBaseWrapper>
  );
};

const getSecretInputNativeType = (visible: boolean): "password" | "text" => {
  if (visible) {
    return "text";
  }

  return "password";
};
