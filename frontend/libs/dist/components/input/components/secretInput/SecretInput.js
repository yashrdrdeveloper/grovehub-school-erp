import { jsx as _jsx, Fragment as _Fragment, jsxs as _jsxs } from "react/jsx-runtime";
import { useState } from "react";
import { InputBase } from "../inputBase";
import { InputBaseWrapper } from "../inputBaseWrapper";
import { INPUT_DEFAULT_DEBOUNCE_MS } from "../../constants/input.defaults";
import { useInputValues } from "../../hooks/useInputValues";
import { getInputNativeProps } from "../../helpers/input.nativeProps";
import { SecretToggle } from "./components/secretToggle";
import { getSecretInputProps } from "./helpers/secretInput.props";
export const SecretInput = (rendererProps) => {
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
    const { "aria-invalid": ariaInvalid, clearable, className, copyEnabled, copyValue, disabled, invalid, onChange, onClear, prefix, readOnly, required, size, suffix, } = secretProps;
    const nativeProps = getInputNativeProps(secretProps);
    const inputType = getSecretInputNativeType(visible);
    const handleChange = (event) => {
        inputValues.setValue(event.currentTarget.value);
        onChange?.(event);
    };
    const handleClear = () => {
        inputValues.clearValue();
        onClear?.();
    };
    const handleToggle = () => setVisible((currentVisible) => !currentVisible);
    const secretSuffix = (_jsxs(_Fragment, { children: [suffix, _jsx(SecretToggle, { onToggle: handleToggle, visible: visible })] }));
    return (_jsx(InputBaseWrapper, { ariaInvalid: ariaInvalid, className: className, clearable: clearable, copyEnabled: copyEnabled, copyValue: copyValue ?? inputValues.value, deviceConfig: deviceConfig, disabled: disabled, invalid: invalid, onClear: handleClear, prefix: prefix, size: size, suffix: secretSuffix, children: _jsx(InputBase, { ...nativeProps, "aria-invalid": ariaInvalid, className: deviceConfig.fieldClassName, disabled: disabled, onChange: handleChange, readOnly: readOnly, ref: inputRef, required: required, type: inputType, value: inputValues.value }) }));
};
const getSecretInputNativeType = (visible) => {
    if (visible) {
        return "text";
    }
    return "password";
};
