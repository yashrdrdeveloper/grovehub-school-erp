import type React from "react";
import { InputBase } from "../inputBase";
import { InputBaseWrapper } from "../inputBaseWrapper";
import { INPUT_DEFAULT_DEBOUNCE_MS } from "../../constants/input.defaults";
import {
  INPUT_PHONE_NATIVE_TYPE,
} from "../../constants/input.nativeType";
import {
  INPUT_PHONE_NUMBER_COUNTRY_FIELD,
  INPUT_PHONE_NUMBER_VALUE_FIELD,
} from "../../constants/input.phoneNumber";
import { useInputValues } from "../../hooks/useInputValues";
import { getPhoneNumberInputFieldName } from "../../helpers/phoneNumberInput.formFieldName";
import type { InputRendererProps } from "../../templates/inputTemplate/types/inputRenderer.props";
import { PhoneCountryPicker } from "./components/phoneCountryPicker";
import { PHONE_NUMBER_INPUT_DEFAULT_VALUE } from "./constants/phoneNumberInput.defaults";
import { getPhoneNumberInputProps } from "./helpers/phoneNumberInput.props";

export const PhoneNumberInput: React.FC<InputRendererProps> = (rendererProps) => {
  const { deviceConfig, inputProps, inputRef } = rendererProps;
  const phoneProps = getPhoneNumberInputProps(inputProps);
  const phoneValues = useInputValues({
    debounceMs: phoneProps?.debounceMs ?? INPUT_DEFAULT_DEBOUNCE_MS,
    defaultValue: PHONE_NUMBER_INPUT_DEFAULT_VALUE,
    isDebounced: phoneProps?.isDebounced,
    onDebouncedValueChange: phoneProps?.onDebouncedValueChange,
    onValueChange: phoneProps?.onValueChange,
    value: phoneProps?.value,
  });

  if (phoneProps === undefined) {
    return null;
  }

  const {
    "aria-invalid": ariaInvalid,
    clearable,
    className,
    copyEnabled,
    copyValue: copyValueOverride,
    countryOptions,
    disabled,
    invalid,
    name,
    onChange,
    onClear,
    readOnly,
    required,
    size,
    suffix,
  } = phoneProps;
  const countryName = getPhoneNumberInputFieldName(
    name,
    INPUT_PHONE_NUMBER_COUNTRY_FIELD,
  );
  const numberName = getPhoneNumberInputFieldName(
    name,
    INPUT_PHONE_NUMBER_VALUE_FIELD,
  );
  const copyValue = `${phoneValues.value.countryCode}${phoneValues.value.value}`;
  const handleCountryCodeChange = (countryCode: string): void => {
    phoneValues.setValue({ ...phoneValues.value, countryCode });
  };
  const handleNumberChange: React.ChangeEventHandler<HTMLInputElement> = (
    event,
  ) => {
    phoneValues.setValue({
      ...phoneValues.value,
      value: event.currentTarget.value,
    });
    onChange?.(event);
  };
  const handleClear = (): void => {
    phoneValues.clearValue();
    onClear?.();
  };
  const countryPicker = (
    <PhoneCountryPicker
      disabled={disabled}
      onValueChange={handleCountryCodeChange}
      options={countryOptions}
      value={phoneValues.value.countryCode}
    />
  );

  return (
    <>
      {countryName !== undefined && (
        <InputBase
          aria-hidden="true"
          disabled={disabled}
          name={countryName}
          tabIndex={-1}
          type="hidden"
          value={phoneValues.value.countryCode}
        />
      )}
      <InputBaseWrapper
        ariaInvalid={ariaInvalid}
        className={className}
        clearable={clearable}
        copyEnabled={copyEnabled}
        copyValue={copyValueOverride ?? copyValue}
        deviceConfig={deviceConfig}
        disabled={disabled}
        invalid={invalid}
        onClear={handleClear}
        prefix={countryPicker}
        size={size}
        suffix={suffix}
      >
        <InputBase
          aria-invalid={ariaInvalid}
          className={deviceConfig.fieldClassName}
          disabled={disabled}
          name={numberName}
          onChange={handleNumberChange}
          readOnly={readOnly}
          ref={inputRef}
          required={required}
          type={INPUT_PHONE_NATIVE_TYPE}
          value={phoneValues.value.value}
        />
      </InputBaseWrapper>
    </>
  );
};
