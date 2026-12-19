import { jsx as _jsx } from "react/jsx-runtime";
import { INPUT_DEFAULT_DEBOUNCE_MS } from "../../constants/input.defaults";
import { useInputValues } from "../../hooks/useInputValues";
import { getInputNativeProps } from "../../helpers/input.nativeProps";
import { TimePicker } from "./components/timePicker";
import { getTimeInputProps } from "./helpers/timeInput.props";
export const TimeInput = (rendererProps) => {
    const { deviceConfig, inputProps, inputRef } = rendererProps;
    const timeProps = getTimeInputProps(inputProps);
    const inputValues = useInputValues({
        debounceMs: timeProps?.debounceMs ?? INPUT_DEFAULT_DEBOUNCE_MS,
        defaultValue: timeProps?.defaultValue ?? "",
        isDebounced: timeProps?.isDebounced,
        onDebouncedValueChange: timeProps?.onDebouncedValueChange,
        onValueChange: timeProps?.onValueChange,
        value: timeProps?.value,
    });
    if (timeProps === undefined) {
        return null;
    }
    const { "aria-invalid": ariaInvalid, clearable, className, copyEnabled, copyValue, disabled, invalid, onChange, onClear, prefix, readOnly, required, size, suffix, } = timeProps;
    const nativeProps = getInputNativeProps(timeProps);
    const handleChange = (event) => {
        inputValues.setValue(event.currentTarget.value);
        onChange?.(event);
    };
    const handleClear = () => {
        inputValues.clearValue();
        onClear?.();
    };
    return (_jsx(TimePicker, { ...nativeProps, "aria-invalid": ariaInvalid, className: className, clearable: clearable, copyEnabled: copyEnabled, copyValue: copyValue ?? inputValues.value, deviceConfig: deviceConfig, disabled: disabled, inputRef: inputRef, invalid: invalid, onChange: handleChange, onClear: handleClear, onValueChange: inputValues.setValue, prefix: prefix, readOnly: readOnly, required: required, size: size, suffix: suffix, value: inputValues.value }));
};
